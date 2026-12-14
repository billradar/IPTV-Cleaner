package main

import (
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestAdminAuthAndQueue(t *testing.T){
 a:=newAdmin(config{Sources:[]string{"https://example.test/?secret=private"},Workers:2})
 h:=a.handler(http.NotFoundHandler(),"token")
 for _,path:=range []string{"/api/status","/api/refresh"}{
  method:="GET";if path=="/api/refresh"{method="POST"}
  r:=httptest.NewRequest(method,path,nil);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=401{t.Fatal(w.Code)}
 }
 for i:=0;i<3;i++{r:=httptest.NewRequest("POST","/api/refresh",nil);r.Header.Set("Authorization","Bearer token");w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=202{t.Fatal(w.Code)}}
 if len(a.trigger)!=1{t.Fatal("queue not coalesced")}
 r:=httptest.NewRequest("GET","/api/status",nil);r.Header.Set("Authorization","Bearer token");w:=httptest.NewRecorder();h.ServeHTTP(w,r)
 if w.Code!=200||strings.Contains(w.Body.String(),"private"){t.Fatal("status failed or secret leaked")}
}
