package studio

import (
	"github.com/xmhrnx/giode/v2"

	"gopdf/ui/theme"
)

// views holds every stateful view, created once.
type views struct {
	s *Studio

	menuRow   *menuRow
	tabs      *docTabStrip
	toolbar   *toolbar
	sidebar   *sidebar
	search    *searchPanel
	viewer    *viewer
	inspector *inspector
	status    *statusBar
	welcome   *welcomeScreen
	pageMenu  *pageMenu

	password    *passwordDialog
	unsaved     *unsavedDialog
	properties  *propertiesDialog
	watermark   *watermarkDialog
	pageNumbers *pageNumbersDialog
	security    *securityDialog
	extract     *extractDialog
	split       *splitDialog
	shortcuts   *shortcutsDialog
	signer      *signatureDialog

	confirm    *confirmDialog
	unlockID   *unlockIDDialog
	digitalIDs *digitalIDsDialog
	sigDetails *signatureDetailsDialog
	sigBanner  *signaturesBanner
	slides     *slideView
}

func newViews(s *Studio) *views {
	v := &views{s: s}
	s.ui = v
	v.pageMenu = newPageMenu(s)
	v.search = newSearchPanel(s)
	v.menuRow = newMenuRow(s)
	v.tabs = newDocTabStrip(s)
	v.toolbar = newToolbar(s)
	v.sidebar = newSidebar(s)
	v.viewer = newViewer(s)
	v.inspector = newInspector(s)
	v.status = newStatusBar(s)
	v.welcome = newWelcomeScreen(s)
	v.password = newPasswordDialog(s)
	v.unsaved = newUnsavedDialog(s)
	v.properties = newPropertiesDialog(s)
	v.watermark = newWatermarkDialog(s)
	v.pageNumbers = newPageNumbersDialog(s)
	v.security = newSecurityDialog(s)
	v.extract = newExtractDialog(s)
	v.split = newSplitDialog(s)
	v.shortcuts = newShortcutsDialog(s)
	v.signer = newSignatureDialog(s)
	v.confirm = newConfirmDialog()
	v.unlockID = newUnlockIDDialog(s)
	v.digitalIDs = newDigitalIDsDialog(s)
	v.sigDetails = newSignatureDetailsDialog(s)
	v.sigBanner = newSignaturesBanner(s)
	v.slides = newSlideView(s)
	return v
}

// root is the whole window.
func (v *views) root() giode.Element {
	if v.s.slides.on && v.s.hasDoc() {
		registerSlideShortcuts(v.s)
		return giode.Stack(giode.Styles{Width: -1, Height: -1}, v.slides.View(), v.s.toasts)
	}
	v.s.slides.on = false // its document was closed
	registerShortcuts(v.s)
	var body giode.Element
	if v.s.hasDoc() {
		body = v.workspace()
	} else {
		body = v.welcome.View()
	}
	kids := append([]giode.Element{v.menuRow.View(), body}, v.overlays()...)
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: theme.Background}, kids...)
}

func (v *views) workspace() giode.Element {
	row := []giode.Element{}
	if v.s.view.sidebar {
		row = append(row, v.sidebar.View())
	}
	row = append(row, v.viewer.View())
	if v.s.view.inspector {
		row = append(row, v.inspector.View())
	}
	return giode.Stack(giode.Styles{Width: -1, FlexGrow: 1},
		v.tabs.View(),
		v.toolbar.View(),
		giode.Row(giode.Styles{Width: -1, FlexGrow: 1, Wrap: giode.WrapNoWrap, Align: giode.AlignStretch}, row...),
		v.status.View(),
	)
}

// overlays paint above the window and take no layout space.
func (v *views) overlays() []giode.Element {
	return append(v.menuRow.panels(),
		dropOverlay(v.s.dragOver),
		v.pageMenu.menu,
		v.password.dialog, v.unsaved.dialog, v.properties.dialog, v.watermark.dialog,
		v.pageNumbers.dialog, v.security.dialog, v.extract.dialog, v.split.dialog, v.shortcuts.dialog, v.signer.dialog,
		v.digitalIDs.dialog, v.sigDetails.dialog, v.unlockID.dialog, v.confirm.dialog,
		v.s.toasts,
	)
}
