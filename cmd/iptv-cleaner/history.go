package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "math"
 "os"
 "path/filepath"
 "sort"
 "time"
)

type observation struct {
 Success float64
 LatencyMS float64
 Samples int
 LastSeen time.Time
}
type qualityHistory map[string]observation

func historyKey(e entry) string {
 digest:=sha256.Sum256([]byte(candidateKey(e)))
 return hex.EncodeToString(digest[:])
}
func loadHistory(path string)(qualityHistory,error){
 h:=make(qualityHistory)
 f,err:=os.Open(path)
 if errors.Is(err,os.ErrNotExist){return h,nil}
 if err!=nil{return nil,err};defer f.Close()
 b,err:=io.ReadAll(io.LimitReader(f,32<<20+1))
 if err!=nil||len(b)>32<<20{return nil,errors.New("history read failed")}
 if json.Unmarshal(b,&h)!=nil||h==nil||len(h)>40000{return nil,errors.New("invalid history")}
 for _,v:=range h{if v.Success<0||v.Success>1||v.LatencyMS<0||v.Samples<1{return nil,errors.New("invalid history observation")}}
 return h,nil
}
func updateHistory(h qualityHistory,rs []result,now time.Time){
 for k,v:=range h{if now.Sub(v.LastSeen)>30*24*time.Hour{delete(h,k)}}
 for _,r:=range rs{
  k:=historyKey(r.e);v,exists:=h[k]
  // Neutral prior prevents one success from outranking a long reliable history.
  if !exists{v.Success=.5}
  success:=0.0;if r.ok{success=1}
  v.Success=.8*v.Success+.2*success
  if r.ok{ms:=float64(r.q.latency)/float64(time.Millisecond);if v.LatencyMS==0{v.LatencyMS=ms}else{v.LatencyMS=.8*v.LatencyMS+.2*ms}}
  if v.Samples<1000000{v.Samples++}
  v.LastSeen=now;h[k]=v
 }
 if len(h)>40000{
  keys:=make([]string,0,len(h));for k:=range h{keys=append(keys,k)}
  sort.Slice(keys,func(i,j int)bool{a,b:=h[keys[i]].LastSeen,h[keys[j]].LastSeen;if a.Equal(b){return keys[i]<keys[j]};return a.Before(b)})
  for _,k:=range keys[:len(keys)-40000]{delete(h,k)}
 }
}
func saveHistory(path string,h qualityHistory)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".history-*");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
 if e=json.NewEncoder(f).Encode(h);e!=nil{return e};if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),path)
}
func rankScore(r result,h qualityHistory)float64{
 v:=h[historyKey(r.e)]
 // Reliability dominates quality; quality is capped at 4K and time is bounded.
 quality:=math.Min(1,math.Sqrt(float64(r.q.pixels)/float64(3840*2160)))
 latency:=1/(1+v.LatencyMS/1000)
 return 60*v.Success+30*quality+10*latency
}
func selectRanked(rs []result,h qualityHistory)[]entry{
 best:=map[string]result{}
 for _,r:=range rs{
  if !r.ok{continue}
  k:=channelKey(r.e);old,exists:=best[k]
  if !exists||rankScore(r,h)>rankScore(old,h)||(rankScore(r,h)==rankScore(old,h)&&candidateKey(r.e)<candidateKey(old.e)){best[k]=r}
 }
 keys:=make([]string,0,len(best));for k:=range best{keys=append(keys,k)};sort.Strings(keys)
 out:=make([]entry,0,len(keys));for _,k:=range keys{out=append(out,best[k].e)};return out
}
