package main

import (
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestSnapshotExpiryAndInvalidation(t *testing.T){
 path:=filepath.Join(t.TempDir(),"best.m3u")
 es:=[]entry{{info:"#EXTINF:-1,Test",address:"https://example.test/live"}}
 if e:=publish(path,es);e!=nil{t.Fatal(e)}
 handler:=freshSubscriptionHandler(path,"test-token",time.Hour)
 check:=func(p string,want int){
  r:=httptest.NewRequest(http.MethodGet,p,nil);r.Header.Set("Authorization","Bearer test-token")
  w:=httptest.NewRecorder();handler.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s: got %d want %d",p,w.Code,want)}
 }
 check("/best.m3u",200);check("/healthz",200)
 old:=time.Now().Add(-2*time.Hour);if e:=os.Chtimes(path,old,old);e!=nil{t.Fatal(e)}
 check("/best.m3u",503);check("/healthz",503)
 if e:=publish(path,es);e!=nil{t.Fatal(e)}
 if e:=invalidateSnapshot(path);e!=nil{t.Fatal(e)}
 check("/best.m3u",503);check("/healthz",503)
 if e:=os.Remove(path+".invalid");e!=nil{t.Fatal(e)}
 check("/best.m3u",200)
 epg:=filepath.Join(filepath.Dir(path),"epg.xml")
 if e:=os.WriteFile(epg,[]byte("<tv/>"),0600);e!=nil{t.Fatal(e)}
 if e:=os.Chtimes(epg,old,old);e!=nil{t.Fatal(e)}
 check("/epg.xml",503)
 now:=time.Now();if e:=os.Chtimes(epg,now,now);e!=nil{t.Fatal(e)}
 check("/epg.xml",200)
}
