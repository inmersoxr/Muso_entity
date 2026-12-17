// Muso adapter. Animation, geometry and emotions use Stackchan: Alive.
#include "face/ProceduralFace.hpp"
#include "persona/IntentEngine.hpp"
#include "PersonaFace.hpp"
#include <cmath>
#include <ctime>
#include <iomanip>
#include <iostream>
#include <locale>
#include <random>
#include <sstream>
#include <string>
using namespace stackchan;
struct Capture final : IDisplay {
 EyeGeometry left,right; MouthGeometry mouth;
 bool begin() override{return true;}
 void clear() override{}
 void drawEye(const EyeGeometry& e,bool r) override{(r?right:left)=e;}
 void drawMouth(const MouthGeometry& m) override{mouth=m;}
 void flush() override{}
};
struct Mode { CharacterMode mode; EventType event; };
static bool getmode(const std::string& m,Mode& v){
 if(m=="idle")v={CharacterMode::Idle,EventType::ResponseEnded};
 else if(m=="attend")v={CharacterMode::Attend,EventType::UserNear};
 else if(m=="listen")v={CharacterMode::Listen,EventType::WakeWord};
 else if(m=="think")v={CharacterMode::Think,EventType::ThinkingStarted};
 else if(m=="speak")v={CharacterMode::Speak,EventType::ResponseStarted};
 else if(m=="react")v={CharacterMode::React,EventType::UserTouched};
 else if(m=="sleep")v={CharacterMode::Sleep,EventType::IdleTimeout};
 else if(m=="error")v={CharacterMode::Error,EventType::Error};
 else return false;
 return true;
}
template<typename T> static void prop(const char* key,T v){std::cout<<'"'<<key<<"\":"<<v;}
static void eye(const EyeGeometry& e){
 std::cout<<'{';
#define P(x) prop(#x,e.x);std::cout<<',';
 P(cx) P(cy) P(width) P(height) P(upperLid) P(lowerLid) P(upperLidTilt)
 P(lowerLidTilt) P(pupilX) P(pupilY) P(pupilScale) P(browTilt)
 P(squint) P(smile) P(cornerTL) P(cornerTR) P(cornerBL)
#undef P
 prop("cornerBR",e.cornerBR); std::cout<<'}';
}
static void mouth(const MouthGeometry& m){
 std::cout<<'{';
#define P(x) prop(#x,m.x);std::cout<<',';
 P(cx) P(cy) P(width) P(smile) P(open) P(cornerL)
#undef P
 prop("cornerR",m.cornerR);std::cout<<'}';
}
int main(int argc,char** argv){
 std::locale::global(std::locale::classic());std::ios::sync_with_stdio(false);
 std::cin.tie(nullptr);std::cout<<std::fixed<<std::setprecision(5);
 uint32_t seed=0;
 if(argc==3&&std::string(argv[1])=="--seed"){
  try {size_t n=0; auto v=std::stoull(argv[2],&n);if(n!=std::string(argv[2]).size()||v>UINT32_MAX)return 2;seed=static_cast<uint32_t>(v);}catch(...){return 2;}
 } else if(argc==1)seed=std::random_device{}();else return 2;
 IntentEngine intent; Capture sink; ProceduralFace face;
 std::string previous,line;bool started=false,lastReduced=false;uint32_t last=0,counter=0;
 while(std::getline(std::cin,line)){
  unsigned long long raw=0;float rms=0;int touch=0,reduced=0,hour=-1;std::string mode,viseme,extra;Mode cmd{};
  std::istringstream in(line);
  bool ok=line.size()<=160&&bool(in>>raw>>mode>>rms>>viseme>>touch>>reduced);
  if(ok&&in>>extra){
   try{size_t used=0;hour=std::stoi(extra,&used);ok=used==extra.size()&&hour>=0&&hour<=23&&!(in>>extra);}catch(...){ok=false;}
  }
  if(!ok||raw>UINT32_MAX||(started&&raw<last)||!getmode(mode,cmd)||!std::isfinite(rms)||rms<0||rms>1||
     (viseme!="ah"&&viseme!="oh"&&viseme!="ee"&&viseme!="neutral")||(touch!=0&&touch!=1)||(reduced!=0&&reduced!=1)){
   std::cout<<"{\"error\":\"invalid_frame\"}\n"<<std::flush;continue;
  }
  const auto now=static_cast<uint32_t>(raw);setFakeArduinoTime(now,now*1000u);
  if(!started){
   intent.begin(); intent.setMotionOutputActive(false,now); intent.seedEntropy(seed); intent.setDemoEnabled(false,now);
   FaceConfig conf{};conf.reducedMotion=reduced!=0;face.begin(&sink,conf);face.seedEntropy(seed);
   intent.setReducedMotion(reduced!=0);lastReduced=reduced!=0;started=true;
  }else if(lastReduced!=(reduced!=0)){face.setReducedMotion(reduced!=0);intent.setReducedMotion(reduced!=0);lastReduced=reduced!=0;}
  if(hour<0&&counter%30==0){const std::time_t wall=std::time(nullptr);if(const auto* loc=std::localtime(&wall))hour=loc->tm_hour;}
  if(hour>=0)intent.applyCircadian(static_cast<uint8_t>(hour));
  if(mode!=previous&&!(mode=="idle"&&previous.empty()))intent.applyEvent({cmd.event,now,1.0f},cmd.mode);
  if(touch)intent.applyEvent({EventType::UserTouched,now,1.0f},cmd.mode==CharacterMode::Idle||cmd.mode==CharacterMode::Sleep?CharacterMode::React:cmd.mode);
  const auto frame=intent.update(now);
  if(mode=="speak"){
   const auto vis=viseme=="ah"?SpeechViseme::Ah:viseme=="oh"?SpeechViseme::Oh:viseme=="ee"?SpeechViseme::Ee:SpeechViseme::Neutral;
   face.setSpeechEnvelope(rms,vis,now);
  }else if(previous=="speak")face.clearSpeechEnvelope(now);
  face.render(frame,now);const auto& t=face.musoAutonomics();
  std::cout<<"{\"left\":";eye(sink.left);
  std::cout<<",\"right\":";eye(sink.right);
  std::cout<<",\"mouth\":";mouth(sink.mouth);std::cout<<',';
#define P(x) prop(#x,t.x);std::cout<<',';
  P(blinkOpen) P(breathY) P(gazeX) P(gazeY) P(blinkCount) P(saccadeCount)
#undef P
  prop("mode",static_cast<unsigned>(frame.mode));std::cout<<',';
  prop("sleepPressure",intent.sleepPressure());std::cout<<"}\n"<<std::flush;
  previous=mode;last=now;++counter;
 }
}
