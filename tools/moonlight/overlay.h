/* SDL2 overlay, drawn only while the user holds Guide. */
typedef struct { int x,y,w,h; } Box;
typedef unsigned char Byte;
extern void *SDL_LoadObject(const char *);
extern void *SDL_LoadFunction(void *,const char *);
extern int SDL_GetRendererOutputSize(void *,int *,int *);
extern int SDL_GetRenderDrawColor(void *,Byte *,Byte *,Byte *,Byte *);
extern int SDL_SetRenderDrawColor(void *,Byte,Byte,Byte,Byte);
extern int SDL_RenderFillRects(void *,const Box *,int);
static void label(void *r,int x,int y,const char *s){
 /* Five rows of three pixels, A-Z followed by 0-9. */
 static const unsigned short font[]={
  025755,065656,034443,065556,074647,074644,034553,055755,072227,
  011152,055655,044447,057755,075555,025552,065644,025573,065655,
  034216,072222,055557,055552,055775,055255,055222,071247,
  075557,026227,071747,071717,055711,074717,074757,071111,075757,075717};
 Box dots[256];int n=0;
 for(;*s;s++,x+=12){
  int i=*s>='A'&&*s<='Z'?*s-'A':*s>='0'&&*s<='9'?26+*s-'0':-1;
  if(i<0)continue;
  for(int j=0;j<15;j++)if(font[i]&(1u<<(14-j))){
   dots[n++]=(Box){x+j%3*3,y+j/3*3,3,3};
   if(n==256){SDL_RenderFillRects(r,dots,n);n=0;}
  }
 }
 if(n)SDL_RenderFillRects(r,dots,n);
}
static void controls(void *r){
 int w,h;Byte a,b,c,d;
 if(SDL_GetRendererOutputSize(r,&w,&h)||w<360||h<266||
    SDL_GetRenderDrawColor(r,&a,&b,&c,&d))return;
 int x=(w-350)/2,y=(h-260)/2;
 Box panel={x,y,350,260},bar={x,y,350,4};
 SDL_SetRenderDrawColor(r,13,23,40,255);SDL_RenderFillRects(r,&panel,1);
 SDL_SetRenderDrawColor(r,84,223,202,255);SDL_RenderFillRects(r,&bar,1);
 label(r,x+14,y+16,desktop?"FN   MOUSE MODE":"FN   GAMEPAD MODE");
 char display[]="DISPLAY 1";display[8]='0'+monitor;
 const char *rows[]={"R1          TOGGLE MOUSE","UP DOWN     ZOOM IN OUT",
 "B           STOP ZOOM","LEFT RIGHT", "X           KEYBOARD","Y           START MENU",
 "MOUSE MODE", "LEFT STICK  MOVE   AB CLICK","RIGHT STICK SCROLL"};
 for(int i=0;i<9;i++){
  if(i==6)SDL_SetRenderDrawColor(r,84,223,202,255);
  else SDL_SetRenderDrawColor(r,240,246,255,255);
  label(r,x+14,y+44+23*i,rows[i]);
  if(i==3)label(r,x+158,y+44+23*i,display);
 }
 SDL_SetRenderDrawColor(r,a,b,c,d);
}
void SDL_RenderPresent(void *r){
 static void (*present)(void *);
 if(!present){
  void *lib=SDL_LoadObject("libSDL2-2.0.so.0");
  if(lib)present=SDL_LoadFunction(lib,"SDL_RenderPresent");
  if(!present)return;
 }
 if(guide)controls(r);
 present(r);
}
