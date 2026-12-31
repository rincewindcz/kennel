FROM --platform=$BUILDPLATFORM debian:trixie-slim AS media
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git ffmpeg gcc-arm-linux-gnueabihf libc6-dev-armhf-cross make pkg-config dpkg-dev xz-utils
WORKDIR /src
RUN git clone --branch v2.7.1 --depth=1 --recursive https://github.com/moonlight-stream/moonlight-embedded.git client && cd client && git rev-parse HEAD | grep '^7754442'
RUN sed -i 's/^Types: deb$/Types: deb deb-src/' /etc/apt/sources.list.d/debian.sources && apt-get update && apt-get source ffmpeg
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev && echo '_Static_assert(__STDC_VERSION__ >= 201112L, "C11 required"); int main(void){return 0;}' | gcc -std=c11 -x c -o /tmp/hostcheck - && /tmp/hostcheck
RUN cd ffmpeg-*/ && (./configure --host-cc=gcc --arch=arm --cpu=cortex-a7 --enable-neon --enable-cross-compile --cross-prefix=arm-linux-gnueabihf- --target-os=linux --disable-everything --disable-autodetect --disable-programs --disable-doc --disable-debug --disable-avdevice --disable-avfilter --disable-avformat --disable-swscale --disable-swresample --disable-postproc --enable-decoder=h264 --enable-parser=h264 --enable-pthreads --enable-shared --disable-static --prefix=/usr/local || { tail -n 100 ffbuild/config.log; exit 1; }) && make -j6 && make DESTDIR=/minimal install
FROM debian:trixie-slim AS client
RUN test "$(dpkg --print-architecture)" = armhf && apt-get update && apt-get install -y --no-install-recommends build-essential git cmake pkg-config python3 libcurl4-openssl-dev libssl-dev libexpat1-dev libavahi-client-dev libavahi-common-dev libevdev-dev libudev-dev libopus-dev libasound2-dev libsdl2-dev uuid-dev libenet-dev libxml2-dev libconfig-dev
COPY --from=media /minimal/usr/local/ /usr/local/
COPY --from=media /src/client/ /src/
WORKDIR /src
ENV PKG_CONFIG_PATH=/usr/local/lib/pkgconfig
RUN ldconfig && pkg-config --modversion libavcodec sdl2 && cmake -S . -B build -DCMAKE_BUILD_TYPE=Release -DCMAKE_C_FLAGS="-O2 -mcpu=cortex-a7 -mfpu=neon-vfpv4" -DENABLE_X11=OFF -DENABLE_CEC=OFF -DENABLE_PULSE=OFF -DENABLE_FFMPEG=ON -DENABLE_SDL=ON && cmake --build build -j4 && cmake --install build && ldconfig
COPY pack.py desktop.c overlay.h /work/
RUN mkdir -p /stage && cp build/moonlight /stage/ && python3 /work/pack.py && readelf -d /stage/moonlight | grep libSDL2 && strip /stage/moonlight
RUN cp -L /usr/lib/arm-linux-gnueabihf/libcrypto.so.3 /usr/lib/arm-linux-gnueabihf/libssl.so.3 /stage/lib/ && gcc -shared -fPIC -O2 -s /work/desktop.c -o /stage/desktop.so
FROM scratch
COPY --from=client /stage/ /
