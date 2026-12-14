package main

import (
 "context"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)
func TestHLSBandwidthAndFallback(t *testing.T){
 if hlsBandwidth("#EXT-X-STREAM-INF:CODECS=\"a,b\",AVERAGE-BANDWIDTH=12,BANDWIDTH=100")!=100{t.Fatal("bad bandwidth")}
 ts:=make([]byte,188*20);for i:=0;i<len(ts);i+=188{ts[i]=0x47}
 mux:=http.NewServeMux()
 mux.HandleFunc("/master",func(w http.ResponseWriter,r *http.Request){w.Write([]byte("#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=10\n/low\n#EXT-X-STREAM-INF:BANDWIDTH=100\n/high\n"))})
 mux.HandleFunc("/high",func(w http.ResponseWriter,r *http.Request){http.Error(w,"unavailable",503)})
 mux.HandleFunc("/low",func(w http.ResponseWriter,r *http.Request){w.Write([]byte("#EXTM3U\n#EXTINF:6,\n/seg\n"))})
 mux.HandleFunc("/seg",func(w http.ResponseWriter,r *http.Request){w.Write(ts)})
 server:=httptest.NewServer(mux);defer server.Close()
 // The fixture injects its own local client; production uses publicClient.
 // Use a transport that maps a supported public-looking URL onto the local fixture.
 transport:=server.Client().Transport
 client:=&http.Client{Transport:rewriteTransport{base:transport,target:server.URL},Timeout:time.Second}
 b,e:=mediaSample(context.Background(),client,"http://example.test/master",0)
 if e!=nil||!isTransportSample(b){t.Fatal("variant fallback failed",e)}
}
type rewriteTransport struct{base http.RoundTripper;target string}
func(t rewriteTransport) RoundTrip(r *http.Request)(*http.Response,error){
 clone:=r.Clone(r.Context())
 local,e:=http.NewRequestWithContext(r.Context(),r.Method,t.target+r.URL.RequestURI(),nil);if e!=nil{return nil,e}
 clone.URL=local.URL
 resp,e:=t.base.RoundTrip(clone)
 if e==nil{resp.Request=r}
 return resp,e
}
func TestTransportPrefilter(t *testing.T){
 if isTransportSample([]byte("<html>not media</html>")){t.Fatal("HTML accepted")}
}
