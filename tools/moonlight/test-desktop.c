#include <assert.h>
#include <stdio.h>
#include <string.h>
#include "desktop.c"
static int press,release,keys,moves,scrolls;
static unsigned char events[40][56]; static int tail,head;
void add(int type,int b,int v){unsigned char *p=events[tail++];memcpy(p,&type,4);p[12]=b;memcpy(p+16,&v,2);}
unsigned SDL_GetTicks(void){static unsigned t;return t+=160;}
int SDL_WaitEventTimeout(void*p,int t){if(head==tail)return 0;memcpy(p,events[head++],56);return 1;}
int LiSendMouseMoveEvent(short a,short b){moves++;return 0;}
int LiSendMouseButtonEvent(char a,int b){if(a==7)press++;if(a==8)release++;return 0;}
int LiSendScrollEvent(signed char a){scrolls++;return 0;}
int LiSendKeyboardEvent(short a,char b,char c){keys++;return 0;}
int main(void){
 unsigned char p[56];add(0x650,0,32767);add(0x650,3,30000);
 for(int i=0;i<4;i++){add(0x651,i,0);add(0x652,i,0);}
 add(0x651,7,0);add(0x651,8,0);add(0x652,7,0);add(0x652,8,0);
 add(0x651,0,0);add(0x652,0,0);
 while(head<tail)SDL_WaitEvent(p);
 assert(!desktop && moves && scrolls && press==2 && release==2 && keys==8);
 add(0x651,8,0);add(0x651,7,0);add(0x652,8,0);add(0x652,7,0);
 while(head<tail)SDL_WaitEvent(p);
 assert(desktop);puts("Desktop input test passed");
}
