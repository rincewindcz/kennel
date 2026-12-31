/* GA36 in-stream desktop controls. SDL2 controller events only. */
extern int SDL_WaitEventTimeout(void*, int);
extern unsigned SDL_GetTicks(void);
extern int LiSendMouseMoveEvent(short,short);
extern int LiSendMouseButtonEvent(char,int);
extern int LiSendKeyboardEvent(short,char,char);
extern int LiSendScrollEvent(signed char);
static int desktop=0,x,y,wheel,clicks;
static unsigned last,scroll;
static int speed(int a){
 int v=(a<0?-a:a)-6000;
 return v<=0?0:(a<0?-1:1)*(1+v*v/10000000);
}
static void reset(void){
 if(clicks&1)LiSendMouseButtonEvent(8,1);
 if(clicks&2)LiSendMouseButtonEvent(8,3);
 x=y=wheel=clicks=0;
}
static void key(int k,int down,int mods){LiSendKeyboardEvent((short)(0x8000|k),down?3:4,mods);}
static void keyboard(void){
 key(0x11,1,2);key(0x5b,1,10);key('O',1,10);key('O',0,10);
 key(0x5b,0,2);key(0x11,0,0);
}
static void tick(void){
 unsigned t=SDL_GetTicks();
 if((x||y)&&t-last>=15){last=t;LiSendMouseMoveEvent(x,y);}
 if(wheel&&t-scroll>=120){scroll=t;LiSendScrollEvent(wheel);}
}
static int guide,neutral,monitor=1;
static unsigned swallowed;
#ifndef DISPLAY_COUNT
#define DISPLAY_COUNT 4
#endif
#if DISPLAY_COUNT < 1 || DISPLAY_COUNT > 9
#error DISPLAY_COUNT must be 1 through 9
#endif
static void display(int direction){
 monitor=(monitor-1+DISPLAY_COUNT+direction)%DISPLAY_COUNT+1;
 key(0x11,1,2);key(0x12,1,6);key(0x10,1,7);
 key(0x6f+monitor,1,7);key(0x6f+monitor,0,7);
 key(0x10,0,6);key(0x12,0,2);key(0x11,0,0);
}
static void win(int k){
 key(0x5b,1,8);
 if(k){key(k,1,8);key(k,0,8);}
 key(0x5b,0,0);
}
#include "overlay.h"
static unsigned char saved[56];
int SDL_WaitEvent(void *ev){
 unsigned char *p=ev;
 for(;;){
  if(neutral){
   __builtin_memcpy(p,saved,56);
   *(unsigned *)ev=0x650;
   p[12]=--neutral;p[13]=0;*(short *)(p+16)=0;
   return 1;
  }
  if(desktop)tick();
  int timeout=desktop&&(x||y||wheel)?8:-1;
  if(!SDL_WaitEventTimeout(ev,timeout)){if(timeout<0)return 0;continue;}
  unsigned type=*(unsigned *)ev;
  if(type==0x654||type==0x100){reset();guide=swallowed=desktop=0;}
  if(type<0x650||type>0x652)return 1;
  int b=p[12],down=type==0x651;
  if(type!=0x650 && b==5){
   guide=down;
   if(down){reset();__builtin_memcpy(saved,p,56);neutral=6;}
   continue;
  }
  if(type!=0x650 && b<32 && (swallowed&(1u<<b))){
   if(!down)swallowed&=~(1u<<b);
   continue;
  }
  if(guide){
   if(type==0x650)continue;
   if(!down)return 1;
   if(b<32)swallowed|=1u<<b;
   switch(b){
    case 10:desktop=!desktop;break;
    case 11:win(0xbb);break;
    case 12:win(0xbd);break;
    case 13:display(-1);break;
    case 14:display(1);break;
    case 1:win(0x1b);break;
    case 2:keyboard();break;
    case 3:win(0);break;
   }
   continue;
  }
  if(!desktop)return 1;
  if(type==0x650){
   int v=*(short *)(p+16);
   if(b==0)x=speed(v);
   if(b==1)y=speed(v);
   if(b==3)wheel=v>14000?-1:v< -14000?1:0;
   /* Forward only neutral values so switching mid-motion cannot leave a held axis. */
   *(short *)(p+16)=0;return 1;
  }
  if(b==0||b==1){
   if(down)clicks|=1<<b;else clicks&=~(1<<b);
   LiSendMouseButtonEvent(down?7:8,b?3:1);
  }else if(b==2&&down)keyboard();
  else if(b==3&&down){key(0x5b,1,8);key(0x5b,0,0);}
  else if(b==4||b==6||b==9||b==10||b==5)return 1;
  else if(b>=11&&b<=14&&down){
   int k=b==11?38:b==12?40:b==13?37:39;key(k,1,0);key(k,0,0);
  }
  if(!down)return 1;
 }
}
