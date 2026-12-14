package main

import (
 "context"
 "errors"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestRefreshPipeline(t *testing.T){
 for _,bin:=range []string{"ffmpeg","ffprobe","sqlite3"}{
  if _,err:=exec.LookPath(bin);err!=nil{if os.Getenv("CI")=="true"{t.Fatal(err)};t.Skip("dependency unavailable",bin)}
 }
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 sample,err:=exec.CommandContext(ctx,"ffmpeg","-v","error","-f","lavfi","-i","color=size=320x240:rate=25:color=blue","-t","1","-c:v","mpeg2video","-threads","1","-f","mpegts","pipe:1").Output()
 if err!=nil{t.Fatal(err)}
 mux:=http.NewServeMux()
 mux.HandleFunc("/list",func(w http.ResponseWriter,r *http.Request){
  w.Write([]byte("#EXTM3U\n#EXTINF:-1 tvg-id=\"A\",A\n/live\n#EXTINF:-1 tvg-id=\"A\",A\n/dead\n#EXTINF:-1,Unsupported\nudp://239.0.0.1:1234\n#EXTINF:-1 tvg-id=\"A\",A\n/live\n"))
 })
 mux.HandleFunc("/live",func(w http.ResponseWriter,r *http.Request){w.Write(sample)})
 mux.HandleFunc("/dead",func(w http.ResponseWriter,r *http.Request){http.Error(w,"expired",410)})
 mux.HandleFunc("/unavailable",func(w http.ResponseWriter,r *http.Request){http.Error(w,"unavailable",503)})
 mux.HandleFunc("/empty",func(w http.ResponseWriter,r *http.Request){w.Write([]byte("#EXTM3U\n#EXTINF:-1,A\n/dead\n"))})
 server:=httptest.NewServer(mux);defer server.Close()
 client:=&http.Client{Transport:rewriteTransport{base:server.Client().Transport,target:server.URL},Timeout:5*time.Second}
 dir:=t.TempDir();target:=filepath.Join(dir,"best.m3u")
 c:=config{DataDir:dir,Workers:2,Sources:[]string{"http://example.test/list","http://example.test/unavailable"}}
 n,err:=refresh(ctx,c,client,target)
 if n!=1||!errors.Is(err,errDegradedRefresh){t.Fatal("partial refresh",n,err)}
 raw,err:=os.ReadFile(target);if err!=nil||strings.Count(string(raw),"#EXTINF:")!=1||!strings.Contains(string(raw),"/live")||strings.Contains(string(raw),"/dead"){t.Fatal("wrong output",err)}
 c.Sources=[]string{"http://example.test/unavailable"}
 if _,err=refresh(ctx,c,client,target);err==nil||invalidated(target){t.Fatal("all source fetch outage should retain prior until TTL")}
 c.Sources=[]string{"http://example.test/empty"}
 if _,err=refresh(ctx,c,client,target);err==nil||!invalidated(target){t.Fatal("verified all-dead snapshot should be unavailable")}
 c.Sources=[]string{"http://example.test/list"}
 if n,err=refresh(ctx,c,client,target);err!=nil||n!=1||invalidated(target){t.Fatal("recovery failed",n,err)}
}
