package pdf

/*
#include <stdlib.h>
#include <stdio.h>
#include <string.h>
#include "mupdf_text.h"

typedef struct {
 stream *in;
 document *doc;
 page *p;
 buffer *buf;
 output *out;
 text_page *text;
 annotation *mark;
 obj *font;
 cmap *map;
 int count;
 char key[48];
 unsigned char *data;
 size_t size;
 char error[256];
} operation;

// Keep the original PDF font alive across redaction. MuPDF discards
// unreferenced resources when it removes the last text using a font.
static void retain_font(ctx *c, operation *op, const char *name, int *mapping) {
 obj *fonts=pdf_dict_gets(c,pdf_page_resources(c,op->p),"Font");
 for (int i=0;i<pdf_dict_len(c,fonts);i++) {
  obj *font=pdf_dict_get_val(c,fonts,i);
  const char *base=pdf_to_name(c,pdf_dict_gets(c,font,"BaseFont"));
  if (strcmp(base,name) && !(strlen(base)>7 && base[6]=='+' && !strcmp(base+7,name))) continue;
  const char *encoding=pdf_to_name(c,pdf_dict_gets(c,font,"Encoding"));
  int composite=!strcmp(pdf_to_name(c,pdf_dict_gets(c,font,"Subtype")),"Type0");
  if (composite && strcmp(encoding,"Identity-H")) continue;
  obj *unicode=pdf_dict_gets(c,font,"ToUnicode");
  if (pdf_is_stream(c,unicode)) {
   op->map=pdf_load_embedded_cmap(c,op->doc,unicode);
   op->count=composite ? 65536 : 256;
   for (int j=0;j<op->count;j++) mapping[j]=pdf_lookup_cmap(op->map,j);
  } else if (strcmp(encoding,"WinAnsiEncoding")) continue;
  op->font=pdf_keep_obj(c,font);
  return;
 }
 strcpy(op->error,"cannot reuse this PDF font, import it or choose another font");
}

static void restore_font(ctx *c, operation *op) {
 obj *res=pdf_page_resources(c,op->p);
 obj *fonts=pdf_dict_gets(c,res,"Font");
 if (!fonts) {
  pdf_dict_puts_drop(c,res,"Font",pdf_new_dict(c,op->doc,1));
  fonts=pdf_dict_gets(c,res,"Font");
 }
 int i=0;
 do {
  snprintf(op->key,sizeof(op->key),"GoPDFOriginal%d",i++);
 } while (pdf_dict_gets(c,fonts,op->key));
 pdf_dict_puts(c,fonts,op->key,op->font);
}

// Keep all exception handling within C. The caller owns op and the output
// copy. No pointers into Go memory survive the call.
static void process(operation *op, unsigned char *data, size_t len, int index, rect *area, const char *font, int *mapping) {
 ctx *c=fz_new_context_imp(NULL,NULL,48<<20,"1.28.0");
 if (!c) { strcpy(op->error,"cannot initialize MuPDF 1.28"); return; }
 if (!save_point(*fz_push_try(c))) if (fz_do_try(c)) {
  op->in=fz_open_memory(c,data,len);
  op->doc=pdf_open_document_with_stream(c,op->in);
  op->p=pdf_load_page(c,op->doc,index);
  op->buf=fz_new_buffer(c,4096);
  op->out=fz_new_output_with_buffer(c,op->buf);
  if (!area) {
   op->text=fz_new_stext_page_from_page(c,op->p,NULL);
   fz_print_stext_page_as_xml(c,op->out,op->text,index);
  } else {
   // Remove only the selected text. Leave artwork, images and any
   // unrelated pending redactions alone.
   if (font) retain_font(c,op,font,mapping);
   redact_options options={0,0,0,0};
   op->mark=pdf_create_annot(c,op->p,pdf_annot_type_from_string(c,"Redact"));
   pdf_set_annot_rect(c,op->mark,*area);
   if (!pdf_apply_redaction(c,op->mark,&options))
    strcpy(op->error,"cannot remove the selected text");
   if (op->font) restore_font(c,op);
   write_options opts={0};
   pdf_parse_write_options(c,&opts,"garbage,compress");
   pdf_write_document(c,op->doc,op->out,&opts);
  }
  fz_close_output(c,op->out);
  unsigned char *bytes;
  op->size=fz_buffer_storage(c,op->buf,&bytes);
  if (op->size && op->size<=2147483647) op->data=malloc(op->size);
  if (op->data) memcpy(op->data,bytes,op->size);
  else strcpy(op->error,"invalid or oversized MuPDF output");
 }
 if (fz_do_catch(c)) snprintf(op->error,sizeof(op->error),"%s",fz_caught_message(c));
 fz_drop_output(c,op->out);
 fz_drop_buffer(c,op->buf);
 fz_drop_stext_page(c,op->text);
 pdf_drop_cmap(c,op->map);
 pdf_drop_obj(c,op->font);
 pdf_drop_annot(c,op->mark);
 pdf_drop_page(c,op->p);
 pdf_drop_document(c,op->doc);
 fz_drop_stream(c,op->in);
 fz_drop_context(c);
}
*/
import "C"

import (
	"errors"
	"unsafe"

	"gopdf/internal/geom"
)

func processText(data []byte, page int, area *geom.Rect, original *textFont) ([]byte, error) {
	if len(data) == 0 || page < 0 {
		return nil, errors.New("invalid page")
	}
	var op C.operation
	var r *C.rect
	if area != nil {
		r = &C.rect{C.float(area.Min.X), C.float(area.Min.Y), C.float(area.Max.X), C.float(area.Max.Y)}
	}
	var font *C.char
	var mapping []C.int
	var codes *C.int
	if original != nil {
		font = C.CString(original.name)
		defer C.free(unsafe.Pointer(font))
		mapping = make([]C.int, 65536)
		codes = &mapping[0]
	}
	C.process(&op, (*C.uchar)(unsafe.Pointer(&data[0])), C.size_t(len(data)), C.int(page), r, font, codes)
	defer C.free(unsafe.Pointer(op.data))
	if op.error[0] != 0 {
		return nil, errors.New(C.GoString(&op.error[0]))
	}
	if original != nil {
		original.name = C.GoString(&op.key[0])
		if op.count > 0 {
			original.short = op.count == 256
			original.codes = map[rune]uint16{}
			for i, r := range mapping[:op.count] {
				if r > 0 {
					original.codes[rune(r)] = uint16(i)
				}
			}
		}
	}
	return C.GoBytes(unsafe.Pointer(op.data), C.int(op.size)), nil
}
