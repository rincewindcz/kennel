/* GA36 desktop launch profile. SDL2 controller events only. */
extern int SDL_WaitEventTimeout(void*, int);
extern unsigned SDL_GetTicks(void);
extern int LiSendMouseMoveEvent(short,short);
extern int LiSendMouseButtonEvent(char,int);
extern int LiSendKeyboardEvent(short,char,char);
extern int LiSendScrollEvent(signed char);
static int desktop=1,x,y,wheel,clicks;
static unsigned sticks,last,scroll;
static int speed(int a){
 int v=(a<0?-a:a)-6000;
 return v<=0?0:(a<0?-1:1)*(1+v*v/30000000);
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
int SDL_WaitEvent(void *ev){
 unsigned char *p=ev;
 for(;;){
  if(desktop)tick();
  int timeout=desktop&&(x||y||wheel)?8:-1;
  if(!SDL_WaitEventTimeout(ev,timeout)){if(timeout<0)return 0;continue;}
  unsigned type=*(unsigned *)ev;
  if(type==0x654||type==0x100){reset();sticks=0;}
  if(type<0x650||type>0x652)return 1;
  int b=p[12],down=type==0x651;
  if(type!=0x650&&(b==7||b==8)){
   unsigned bit=1u<<(b-7);
   if(down)sticks|=bit;else sticks&=~bit;
   if(down&&sticks==3){reset();desktop=!desktop;}
   if(!down)return 1;
   if(desktop||sticks==3)continue;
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
