#pragma once
#include "app.h"
#include <cstring>
#include <algorithm>
#include <array>
#include <cmath>
#include <sstream>
#include <sys/socket.h>
#include <sys/un.h>
#include <unistd.h>

class Calibration final : public Screen {
    using Axes = std::array<int,4>;
    Axes raw{}, center{}, radius{}, low{}, high{}, sum{};
    int dead=6, gain=100, fuzz=3, field=0, samples=0;
    enum Phase { Test, Center, Sweep, Review } phase=Test;
    bool connected=false, original=false;
    Uint64 begin=0, last=0;
    std::string note;
    // The optional service owns the hardware. No shell or user-supplied paths.
    bool exchange(std::string request, bool config) {
        sockaddr_un addr{};
        addr.sun_family=AF_UNIX;
        std::strcpy(addr.sun_path,"/run/kennel-pad.sock");
        int fd=socket(AF_UNIX,SOCK_STREAM|SOCK_CLOEXEC,0);
        if(fd<0) return false;
        timeval wait{0,request=="read"?40000:500000};
        setsockopt(fd,SOL_SOCKET,SO_RCVTIMEO,&wait,sizeof wait);
        setsockopt(fd,SOL_SOCKET,SO_SNDTIMEO,&wait,sizeof wait);
        char buf[256]; int n=-1;
        request+='\n';
        if(connect(fd,(sockaddr*)&addr,sizeof addr)==0 &&
           send(fd,request.data(),request.size(),MSG_NOSIGNAL)==(ssize_t)request.size())
            n=recv(fd,buf,sizeof buf,MSG_WAITALL);
        ::close(fd);
        if(n<=0||buf[n-1]!='\n')return false;
        std::istringstream in(std::string(buf,n));
        for(auto& v:raw) if(!(in>>v))return false;
        if(config){
            for(auto& v:center)if(!(in>>v))return false;
            for(auto& v:radius)if(!(in>>v))return false;
            if(!(in>>dead>>gain>>fuzz))return false;
        }
        return true;
    }
    void save(bool factory){
        std::string s="save";
        for(auto a:{center,radius})for(int v:a)s+=" "+std::to_string(v);
        s+=" "+std::to_string(dead)+" "+std::to_string(gain)+" "+std::to_string(fuzz);
        if(!exchange(factory?"reset":s,true)){app.toast("Calibration failed. Check service.");return;}
        phase=Test;original=false;note="Applied. Reopen games to refresh input.";
    }
    void measure(){
        phase=Center;begin=SDL_GetTicks();samples=0;sum.fill(0);
        low.fill(255);high.fill(0);note.clear();
    }
public:
    Calibration(){connected=exchange("read",true);}
    bool live() const override{return true;}
    std::string title() const override{return "Controller calibration";}
    std::vector<Hint> hints() const override{
        if(!connected)return {{Key::Back,"Back"}};
        if(phase==Center)return {{Key::Back,"Cancel"}};
        if(phase==Sweep)return {{Key::Confirm,"Review"},{Key::Back,"Cancel"}};
        return {{Key::Confirm,phase==Review?"Save":"Calibrate"},{Key::X,original?"Preview":"Raw"},
                {Key::Y,"Defaults"},{Key::Back,phase==Review?"Cancel":"Back"}};
    }
    void input(const KeyEvent& e) override{
        if(e.stick)return;
        if(e.key==Key::Back&&!e.repeat){
            if(phase==Test||!connected){close();return;}
            phase=Test;connected=exchange("read",true);note.clear();return;
        }
        if(!connected||phase==Center)return;
        if(phase==Sweep){
            if(e.key!=Key::Confirm||e.repeat)return;
            Axes span{};
            for(int i=0;i<4;i++){
                int travel=std::min(center[i]-low[i],high[i]-center[i]);
                if(travel<60){note="Reach all four edges on both sticks.";return;}
                span[i]=travel-4;
            }
            radius=span;phase=Review;original=false;note="Preview changes, then save.";return;
        }
        if(e.key==Key::Confirm&&!e.repeat){
            if(phase==Review)save(false);else measure();
        }else if(e.key==Key::X&&!e.repeat)original=!original;
        else if(e.key==Key::Y&&!e.repeat)
            app.confirm("gamepad-2","Restore defaults","Reset both sticks to factory settings?","Reset",[this]{save(true);});
        else if(e.key==Key::Up||e.key==Key::Down)field=(field+(e.key==Key::Up?2:1))%3;
        else if(e.key==Key::Left||e.key==Key::Right){
            int d=e.key==Key::Right?1:-1;
            if(field==0)dead=std::clamp(dead+d,0,20);
            if(field==1)gain=std::clamp(gain+5*d,100,150);
            if(field==2)fuzz=std::clamp(fuzz+d,0,15);
            phase=Review;original=false;note="Preview changes, then save.";
        }
    }
    void update() override{
        if(closing())return;
        anim::keepAlive();
        if(!connected)return;
        auto now=SDL_GetTicks();
        if(now-last<25)return;
        last=now;
        if(!exchange("read",false)){connected=false;phase=Test;return;}
        if(phase!=Center&&phase!=Sweep)return;
        for(int i=0;i<4;i++){
            low[i]=std::min(low[i],raw[i]); high[i]=std::max(high[i],raw[i]);
            if(phase==Center)sum[i]+=raw[i];
        }
        if(phase!=Center||++samples<6||now-begin<3000)return;
        for(int i=0;i<4;i++){
            if(high[i]-low[i]>12||low[i]<96||high[i]>158){
                measure();note="Keep both sticks still.";return;
            }
        }
        for(int i=0;i<4;i++)center[i]=(sum[i]+samples/2)/samples;
        phase=Sweep;note.clear();
    }
    void draw() override{
        bool base=original||phase==Sweep||phase==Center;
        auto line=[](std::string t,float y,Color c){gfx.text(Font::SmallBold,t,gfx.W/2.f,y,c,gfx.W-30,Align::Center);};
        std::string label=!connected?"Live gamepad test  /  Calibration service unavailable":
            phase==Center?"Release both sticks for 3 seconds":
            phase==Sweep?"Rotate both sticks in full circles":base?"Raw input":"Calibrated preview";
        line(label,48,theme::text);
        for(int i=0;i<4;i+=2){
            float x=gfx.W*(i?0.72f:0.28f),y=166;
            auto value=[&](int j){
                if(!connected)return ::input.stickAxis(j)/32768.f;
                if(base)return (raw[j]-127.5f)/127.5f;
                int v=raw[j]-center[j],r=std::max(1,radius[j]*100/gain-dead);
                return std::clamp(std::copysign(float(std::max(0,std::abs(v)-dead))/r,float(v)),-1.f,1.f);
            };
            float a=value(i),b=value(i+1);
            gfx.stroke({x-78,y-78,156,156},78,2,theme::dim);
            gfx.round({x-77,y-1,154,2},1,theme::line);
            gfx.round({x-1,y-77,2,154},1,theme::line);
            gfx.round({x+76*a-6,y+76*b-6,12,12},6,theme::good);
            std::string t=i?"Right   ":"Left   ";
            t+=std::to_string(std::lround(100*a))+"%    "+std::to_string(std::lround(100*b))+"%";
            gfx.text(Font::SmallBold,t,x,250,theme::text,260,Align::Center);
        }
        if(!connected)return;
        if(phase==Center||phase==Sweep){
            for(int i=0;i<4;i++){
                std::string name[]={"Left X","Left Y","Right X","Right Y"};
                line(name[i]+"     "+std::to_string(low[i])+"  -  "+std::to_string(high[i]),288+28*i,theme::dim);
            }
        }else{
            std::string rows[]={"Deadzone     "+std::to_string(dead),"Sensitivity     "+std::to_string(gain)+"%","Filtering     "+std::to_string(fuzz)};
            for(int i=0;i<3;i++)line(i==field?"<   "+rows[i]+"   >":rows[i],286+i*31,i==field?theme::good:theme::dim);
        }
        line(note.empty()&&phase!=Sweep&&phase!=Center?"D-pad to select and adjust":note,402,theme::text);
    }
};
