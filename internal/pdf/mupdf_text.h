// Public MuPDF 1.28 ABI linked by go-fitz v1.28.3. The Go binding doesn't
// expose structured text or individual redactions. Keep handles opaque and
// check the runtime version when creating each context.
#include <stddef.h>
#include <setjmp.h>
typedef struct fz_context ctx;
typedef struct fz_stream stream;
typedef struct fz_buffer buffer;
typedef struct fz_output output;
typedef struct pdf_document document;
typedef struct pdf_page page;
typedef struct pdf_annot annotation;
typedef struct fz_stext_page text_page;
typedef struct {float x0,y0,x1,y1;} rect;
typedef struct {int black_boxes, image_method, line_art, text;} redact_options;
typedef struct {
 int incremental, pretty, ascii, compress, images, fonts, decompress, garbage;
 int linear, clean, sanitize, appearance, encrypt, keep_id, permissions;
 char owner[128], user[128];
 int snapshot, metadata, objstms, effort, labels;
} write_options;

ctx *fz_new_context_imp(const void*, const void*, size_t, const char*);
void fz_drop_context(ctx*);
#ifdef _WIN32
#define save_point setjmp
jmp_buf *fz_push_try(ctx*);
#else
#define save_point(buf) sigsetjmp(buf,0)
sigjmp_buf *fz_push_try(ctx*);
#endif
int fz_do_try(ctx*);
int fz_do_catch(ctx*);
const char *fz_caught_message(ctx*);
stream *fz_open_memory(ctx*,const unsigned char*,size_t);
void fz_drop_stream(ctx*,stream*);
document *pdf_open_document_with_stream(ctx*,stream*);
void pdf_drop_document(ctx*,document*);
page *pdf_load_page(ctx*,document*,int);
void pdf_drop_page(ctx*,page*);
buffer *fz_new_buffer(ctx*,size_t);
void fz_drop_buffer(ctx*,buffer*);
size_t fz_buffer_storage(ctx*,buffer*,unsigned char**);
output *fz_new_output_with_buffer(ctx*,buffer*);
void fz_close_output(ctx*,output*);
void fz_drop_output(ctx*,output*);
text_page *fz_new_stext_page_from_page(ctx*,void*,const void*);
void fz_print_stext_page_as_xml(ctx*,output*,text_page*,int);
void fz_drop_stext_page(ctx*,text_page*);
int pdf_annot_type_from_string(ctx*,const char*);
annotation *pdf_create_annot(ctx*,page*,int);
void pdf_set_annot_rect(ctx*,annotation*,rect);
int pdf_apply_redaction(ctx*,annotation*,redact_options*);
void pdf_drop_annot(ctx*,annotation*);
write_options *pdf_parse_write_options(ctx*,write_options*,const char*);
void pdf_write_document(ctx*,document*,output*,const write_options*);

typedef struct pdf_obj obj;
typedef struct pdf_cmap cmap;
obj *pdf_page_resources(ctx*,page*);
obj *pdf_dict_gets(ctx*,obj*,const char*);
int pdf_dict_len(ctx*,obj*);
obj *pdf_dict_get_val(ctx*,obj*,int);
const char *pdf_to_name(ctx*,obj*);
obj *pdf_keep_obj(ctx*,obj*);
void pdf_drop_obj(ctx*,obj*);
obj *pdf_new_dict(ctx*,document*,int);
void pdf_dict_puts_drop(ctx*,obj*,const char*,obj*);
void pdf_dict_puts(ctx*,obj*,const char*,obj*);
int pdf_is_stream(ctx*,obj*);
cmap *pdf_load_embedded_cmap(ctx*,document*,obj*);
int pdf_lookup_cmap(cmap*,unsigned int);
void pdf_drop_cmap(ctx*,cmap*);
