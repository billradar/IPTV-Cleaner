package main

import (
 "context"
 "errors"
 "net/http"
 "net/url"
 "strconv"
 "strings"
)

type variantCandidate struct{uri string;bandwidth int64}
func hlsBandwidth(line string)int64{
 // Attribute lists can contain quoted commas. Only exact BANDWIDTH is accepted.
 attrs:=strings.TrimPrefix(line,"#EXT-X-STREAM-INF:")
 quoted:=false;start:=0
 for i:=0;i<=len(attrs);i++{
  if i<len(attrs)&&attrs[i]=='"'{quoted=!quoted}
  if i==len(attrs)||(attrs[i]==','&&!quoted){
   k,v,ok:=strings.Cut(strings.TrimSpace(attrs[start:i]),"=")
   if ok&&k=="BANDWIDTH"{n,e:=strconv.ParseInt(v,10,64);if e==nil&&n>0{return n};return 0}
   start=i+1
  }
 }
 return 0
}
func resolveMedia(ctx context.Context,client *http.Client,base *url.URL,uri string,depth int)([]byte,error){
 u,e:=url.Parse(uri);if e!=nil{return nil,errors.New("invalid HLS URI")}
 target:=base.ResolveReference(u)
 if base.Scheme=="https"&&target.Scheme!="https"{return nil,errors.New("TLS downgrade blocked")}
 return mediaSample(ctx,client,target.String(),depth+1)
}
func isTransportSample(b []byte)bool{
 // MPEG-TS sync bytes at consecutive 188-byte boundaries. This is only a
 // cheap prefilter; successful offline decoding remains mandatory.
 for offset:=0;offset<188&&offset+4*188<len(b);offset++{
  good:=true
  for j:=0;j<5;j++{if b[offset+j*188]!=0x47{good=false;break}}
  if good{return true}
 }
 return false
}
