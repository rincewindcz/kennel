#include <assert.h>
#include <stdio.h>
#include <string.h>
#include "desktop.c"
static int drawn,presented;
static void fake(void *r){presented++;}
void *SDL_LoadObject(const char *n){return (void *)1;}
void *SDL_LoadFunction(void *l,const char *n){return fake;}
int SDL_GetRendererOutputSize(void *r,int *w,int *h){*w=640;*h=360;return 0;}
int SDL_GetRenderDrawColor(void *r,Byte *a,Byte *b,Byte *c,Byte *d){*a=*b=*c=*d=0;return 0;}
int SDL_SetRenderDrawColor(void *r,Byte a,Byte b,Byte c,Byte d){return 0;}
int SDL_RenderFillRects(void *r,const Box *b,int n){
 for(int i=0;i<n;i++)assert(b[i].x>=145&&b[i].x+b[i].w<=495&&b[i].y>=50&&b[i].y+b[i].h<=310);
 drawn+=n;return 0;
}
static int press,release,keys,moves,scrolls;
static unsigned char events[100][56]; static int tail,head;
void add(int type,int b,int v){unsigned char *p=events[tail++];memcpy(p,&type,4);p[12]=b;memcpy(p+16,&v,2);}
unsigned SDL_GetTicks(void){static unsigned t;return t+=160;}
int SDL_WaitEventTimeout(void*p,int t){if(head==tail)return 0;memcpy(p,events[head++],56);return 1;}
int LiSendMouseMoveEvent(short a,short b){moves++;return 0;}
int LiSendMouseButtonEvent(char a,int b){if(a==7)press++;if(a==8)release++;return 0;}
int LiSendScrollEvent(signed char a){scrolls++;return 0;}
int LiSendKeyboardEvent(short a,char b,char c){keys++;return 0;}
static void combo(void){
 add(0x651,5,0);add(0x651,10,0);add(0x652,5,0);add(0x652,10,0);
}
static void drain(void){
 unsigned char p[56];
 while(head<tail||neutral){
  if(SDL_WaitEvent(p))assert(*(unsigned *)p==0x650&&*(short *)(p+16)==0);
 }
}
int main(void){
 unsigned char p[56];
 assert(!desktop);
 add(0x651,10,0);add(0x652,10,0);
 assert(SDL_WaitEvent(p)&&p[12]==10);
 assert(SDL_WaitEvent(p)&&p[12]==10);
 assert(speed(32767)==72&&speed(-32768)==-72&&speed(6001)==1);
 SDL_RenderPresent(NULL);assert(!drawn&&presented==1);
 add(0x651,5,0);drain();SDL_RenderPresent(NULL);assert(drawn>500&&presented==2);
 int buttons[]={11,12,1,13,14,2,3};
 for(int i=0;i<7;i++){
  add(0x651,buttons[i],0);add(0x652,buttons[i],0);drain();
  if(i==3)assert(monitor==4);
 }
 assert(keys==36&&monitor==1);keys=0;
 add(0x652,5,0);drain();assert(!guide&&!swallowed);
 combo();drain();assert(desktop);
 add(0x650,0,32767);add(0x650,3,30000);
 for(int i=0;i<4;i++){add(0x651,i,0);add(0x652,i,0);}
 while(head<tail)SDL_WaitEvent(p);
 assert(moves && scrolls && press==2 && release==2 && keys==8);
 add(0x651,0,0);combo();drain();
 assert(!desktop && release==3 && !x && !wheel);
 add(0x651,0,0);assert(SDL_WaitEvent(p)&&p[12]==0);
 puts("In-stream toggle test passed");
}
