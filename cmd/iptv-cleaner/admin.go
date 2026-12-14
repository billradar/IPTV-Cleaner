package main

import (
 "crypto/subtle"
 "encoding/json"
 "errors"
 "net/http"
 "sync"
 "time"
 _ "embed"
)

//go:embed web/index.html
var adminHTML []byte
//go:embed web/admin.js
var adminJS []byte
//go:embed web/admin.css
var adminCSS []byte

type adminStatus struct {
 Running bool
 Pending bool
 Sources int
 EPGSources int
 Workers int
 IntervalSeconds int
 LastStarted time.Time
 LastFinished time.Time
 LastSuccess time.Time
 Channels int
 Result string
}
type adminState struct{
 mu sync.Mutex
 status adminStatus
 trigger chan struct{}
}
func newAdmin(c config)*adminState{
 return &adminState{status:adminStatus{Sources:len(c.Sources),EPGSources:len(c.EPGSources),Workers:c.Workers,IntervalSeconds:c.IntervalSeconds,Result:"not run"},trigger:make(chan struct{},1)}
}
func(a *adminState) begin(){a.mu.Lock();defer a.mu.Unlock();a.status.Running=true;a.status.LastStarted=time.Now().UTC()}
func(a *adminState) finish(n int,e error){
 a.mu.Lock();defer a.mu.Unlock()
 a.status.Running=false;a.status.LastFinished=time.Now().UTC()
 if e!=nil&&!errors.Is(e,errDegradedRefresh){a.status.Result="failed; previous snapshot may be stale or invalidated";return}
 a.status.Result="success";if errors.Is(e,errDegradedRefresh){a.status.Result="degraded; published verified channels only"};a.status.Channels=n;a.status.LastSuccess=a.status.LastFinished
}
func(a *adminState) snapshot()adminStatus{
 a.mu.Lock();defer a.mu.Unlock();s:=a.status;s.Pending=len(a.trigger)>0;return s
}
func(a *adminState) handler(next http.Handler,token string)http.Handler{
 mux:=http.NewServeMux()
 asset:=func(content []byte,kind string)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type",kind);w.Write(content)}}
 mux.HandleFunc("GET /admin",asset(adminHTML,"text/html; charset=utf-8"))
 mux.HandleFunc("GET /admin.js",asset(adminJS,"text/javascript; charset=utf-8"))
 mux.HandleFunc("GET /admin.css",asset(adminCSS,"text/css; charset=utf-8"))
 auth:=func(h http.HandlerFunc)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){
  if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+token))!=1{http.Error(w,"unauthorized",401);return};h(w,r)
 }}
 mux.HandleFunc("GET /api/status",auth(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(a.snapshot())
 }))
 mux.HandleFunc("POST /api/refresh",auth(func(w http.ResponseWriter,r *http.Request){
  // A buffered trigger coalesces repeated requests. A single worker loop executes refreshes.
  select{case a.trigger<-struct{}{}:default:}
  w.WriteHeader(http.StatusAccepted)
 }))
 mux.Handle("/",next)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","private, no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Referrer-Policy","no-referrer")
  w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
  mux.ServeHTTP(w,r)
 })
}
