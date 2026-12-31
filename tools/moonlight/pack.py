import pathlib as pl,re,subprocess as sp,shutil as sh
out=pl.Path('/stage/lib')
out.mkdir(exist_ok=True,parents=True)
lib=pl.Path('/usr/lib/arm-linux-gnueabihf')
roots=[lib,pl.Path('/lib/arm-linux-gnueabihf'),pl.Path('/usr/local/lib'),pl.Path('/lib')]
skip=re.compile(r'^lib(c|m|dl|pthread|resolv|rt|gcc_s|stdc\+\+|SDL2-2\.0|udev|evdev|asound|z|uuid|expat|dbus-1|ssl|crypto)\.so\.')
def copydeps(p):
 for dep in re.findall(r'Shared library: \[(.+?)\]',sp.check_output(['readelf','-d',str(p)],text=True)):
  if skip.match(dep) or dep.startswith('ld-linux') or (out/dep).exists():continue
  src=next((x/dep for x in roots if (x/dep).exists()),None)
  if not src:raise Exception(dep)
  sh.copyfile(src,out/dep)
  copydeps(out/dep)
for exe in ['moonlight']:
 copydeps('/stage/'+exe)
print(sorted(x.name for x in out.iterdir()))
