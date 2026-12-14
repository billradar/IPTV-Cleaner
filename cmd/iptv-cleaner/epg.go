package main

import (
 "bytes"
 "compress/gzip"
 "context"
 "encoding/xml"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"
)

const maxEPG = 32<<20
type epgNode struct{
 ID string `xml:"id,attr,omitempty"`
 Channel string `xml:"channel,attr,omitempty"`
 Start string `xml:"start,attr,omitempty"`
 Stop string `xml:"stop,attr,omitempty"`
 Content string `xml:",innerxml"`
}
type guide struct{
 XMLName xml.Name `xml:"tv"`
 Channels []epgNode `xml:"channel"`
 Programmes []epgNode `xml:"programme"`
}
func readGuide(b []byte)(guide,error){
 var g guide
 if len(b)>=2&&b[0]==0x1f&&b[1]==0x8b{
  z,e:=gzip.NewReader(bytes.NewReader(b));if e!=nil{return g,e};defer z.Close()
  b,e=io.ReadAll(io.LimitReader(z,maxEPG+1));if e!=nil{return g,e}
 }
 if len(b)>maxEPG{return g,errors.New("EPG too large")}
 // Go XML decoding does not resolve external entities. Reject directives to avoid forwarding them.
 if bytes.Contains(bytes.ToUpper(b),[]byte("<!DOCTYPE"))||bytes.Contains(bytes.ToUpper(b),[]byte("<!ENTITY")){return g,errors.New("XML directives not accepted")}
 if e:=xml.Unmarshal(b,&g);e!=nil{return g,e}
 return g,nil
}
func guideTime(s string)(time.Time,error){
 s=strings.TrimSpace(s)
 for _,layout:=range []string{"20060102150405 -0700","20060102150405"}{if t,e:=time.Parse(layout,s);e==nil{return t,nil}}
 return time.Time{},errors.New("unsupported XMLTV time")
}
func mergeGuides(gs []guide,es []entry,now time.Time)guide{
 // Exact, case-insensitive ID matching only; ambiguous IDs remain unmatched.
 ids:=map[string]string{};ambiguous:=map[string]bool{}
 for _,e:=range es{a,_:=splitInfo(e.info);id:=attribute(a,"tvg-id");k:=norm(id);if k==""{continue};if old,ok:=ids[k];ok&&old!=id{ambiguous[k]=true};ids[k]=id}
 channels:=map[string]epgNode{};programmes:=map[string]epgNode{}
 for _,g:=range gs{
  for _,ch:=range g.Channels{k:=norm(ch.ID);id,ok:=ids[k];if !ok||ambiguous[k]{continue};if _,ok:=channels[id];!ok{ch.ID=id;channels[id]=ch}}
  for _,p:=range g.Programmes{
   k:=norm(p.Channel);id,ok:=ids[k];if !ok||ambiguous[k]{continue}
   start,e:=guideTime(p.Start);if e!=nil{continue};stop,e:=guideTime(p.Stop);if e!=nil||!stop.After(now)||!stop.After(start)||start.After(now.Add(14*24*time.Hour)){continue}
   p.Channel=id;key:=id+"\x00"+start.UTC().Format(time.RFC3339)
   if _,ok:=programmes[key];!ok{programmes[key]=p}
  }
 }
 var out guide
 for _,ch:=range channels{out.Channels=append(out.Channels,ch)}
 for _,p:=range programmes{if _,ok:=channels[p.Channel];ok{out.Programmes=append(out.Programmes,p)}}
 sort.Slice(out.Channels,func(i,j int)bool{return out.Channels[i].ID<out.Channels[j].ID})
 sort.Slice(out.Programmes,func(i,j int)bool{a,b:=out.Programmes[i],out.Programmes[j];if a.Channel!=b.Channel{return a.Channel<b.Channel};at,_:=guideTime(a.Start);bt,_:=guideTime(b.Start);return at.Before(bt)})
 return out
}
func refreshEPG(ctx context.Context,client *http.Client,sources []string,es []entry,path string)error{
 var guides []guide
 var total int
 for _,source:=range sources{
  b,_,e:=download(ctx,client,source,maxEPG,false);if e!=nil{return e}
  g,e:=readGuide(b);if e!=nil{return e}
  total+=len(g.Channels)+len(g.Programmes);if total>100000{return errors.New("EPG aggregate entry limit exceeded")}
  // Reduce retained input immediately; keep programme/channel matches only.
  guides=append(guides,mergeGuides([]guide{g},es,time.Now()))
 }
 g:=mergeGuides(guides,es,time.Now())
 if len(g.Programmes)==0{return errors.New("no matching programmes")}
 f,e:=os.CreateTemp(filepath.Dir(path),".epg-*");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
 if _,e=io.WriteString(f,xml.Header);e!=nil{return e}
 if e=xml.NewEncoder(f).Encode(g);e!=nil{return e}
 if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),path)
}
