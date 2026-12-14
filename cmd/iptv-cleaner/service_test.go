package main

import (
 "context"
 "os/exec"
 "net/http"
 "net/http/httptest"
 "net/netip"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestPublicAddresses(t *testing.T){
 for _,s:=range []string{"127.0.0.1","169.254.169.254","10.0.0.1","100.64.1.1","::1","::ffff:192.168.1.1","fc00::1","fe80::1","64:ff9b::a00:1"}{if allowedIP(netip.MustParseAddr(s)){t.Fatal("allowed",s)}}
 for _,s:=range []string{"1.1.1.1","2606:4700:4700::1111"}{if !allowedIP(netip.MustParseAddr(s)){t.Fatal("blocked",s)}}
}
func TestSelection(t *testing.T){
 a:=entry{info:"#EXTINF:-1 tvg-id=\"CCTV1\" group-title=\"China\",CCTV-1",address:"https://example.test/a?sig=123"}
 b:=entry{info:"#EXTINF:-1 tvg-id=\"cctv1\",CCTV 1",address:"https://example.test/b"}
 c:=entry{info:"#EXTINF:-1 tvg-id=\"CCTV1\",CCTV 1",address:"https://example.test/c"}
 out:=selectBest([]result{{a,quality{1920*1080,time.Second},true},{b,quality{1280*720,time.Millisecond},true},{c,quality{3840*2160,time.Millisecond},false}})
 if len(out)!=1||out[0].address!=a.address{t.Fatalf("wrong selection: %v",out)}
}
func TestAtomicAndAuth(t *testing.T){
 path:=filepath.Join(t.TempDir(),"best.m3u")
 a:=entry{info:"#EXTINF:-1,Test",address:"https://example.test/live"}
 if e:=publish(path,[]entry{a});e!=nil{t.Fatal(e)}
 before,_:=os.ReadFile(path)
 if publish(path,nil)==nil{t.Fatal("empty accepted")}
 after,_:=os.ReadFile(path);if string(before)!=string(after){t.Fatal("snapshot overwritten")}
 h:=subscriptionHandler(path,"123456789012345678901234")
 for _,auth:=range []string{"","Bearer 123456789012345678901234"}{
  r:=httptest.NewRequest(http.MethodGet,"/best.m3u",nil);r.Header.Set("Authorization",auth);w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if auth==""&&w.Code!=401{t.Fatal(w.Code)}
  if auth!=""&&(w.Code!=200||!strings.Contains(w.Body.String(),a.address)){t.Fatal(w.Code)}
 }
}

func TestDecodeSynthetic(t *testing.T){
 for _,name:=range []string{"ffmpeg","ffprobe"}{if _,err:=exec.LookPath(name);err!=nil{if os.Getenv("CI")=="true"{t.Fatal("required media tool missing",name)};t.Skip("media tools unavailable")}}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 b,err:=exec.CommandContext(ctx,"ffmpeg","-v","error","-f","lavfi","-i","color=size=320x240:rate=25:color=blue","-t","1","-c:v","mpeg2video","-threads","1","-f","mpegts","pipe:1").Output()
 if err!=nil{t.Fatal(err)}
 pixels,err:=verifySample(ctx,b);if err!=nil||pixels!=320*240{t.Fatalf("decode: %d %v",pixels,err)}
 if _,err:=verifySample(ctx,[]byte("<html>expired</html>"));err==nil{t.Fatal("non-media accepted")}
}
