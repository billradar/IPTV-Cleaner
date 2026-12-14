package main

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestHistoryRankingAndRecovery(t *testing.T){
 a:=entry{info:"#EXTINF:-1,Test",address:"https://example.test/a?secret=private"}
 b:=entry{info:a.info,address:"https://example.test/b"}
 reliable:=result{a,quality{1920*1080,time.Second},true}
 flaky:=result{b,quality{3840*2160,time.Millisecond},false}
 h:=make(qualityHistory)
 for i:=0;i<20;i++{updateHistory(h,[]result{reliable,flaky},time.Now())}
 flaky.ok=true;updateHistory(h,[]result{reliable,flaky},time.Now())
 if got:=selectRanked([]result{reliable,flaky},h);len(got)!=1||got[0].address!=a.address{t.Fatal("history not prioritized")}
 reliable.ok=false
 if got:=selectRanked([]result{reliable,flaky},h);len(got)!=1||got[0].address!=b.address{t.Fatal("failed candidate not excluded")}
 path:=filepath.Join(t.TempDir(),"history.json")
 if err:=saveHistory(path,h);err!=nil{t.Fatal(err)}
 raw,err:=os.ReadFile(path);if err!=nil||strings.Contains(string(raw),"private"){t.Fatal("raw URL leaked")}
 loaded,err:=loadHistory(path);if err!=nil||len(loaded)!=2{t.Fatal("history reload failed",err)}
 updateHistory(loaded,nil,time.Now().Add(31*24*time.Hour));if len(loaded)!=0{t.Fatal("old history retained")}
}
