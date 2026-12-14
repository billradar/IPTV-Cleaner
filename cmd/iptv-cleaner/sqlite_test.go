package main
import (
 "context"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "time"
)
func TestSQLiteMigration(t *testing.T){
 if _,e:=exec.LookPath("sqlite3");e!=nil{if os.Getenv("CI")=="true"{t.Fatal(e)};t.Skip("sqlite3 absent")}
 ctx:=context.Background();dir:=t.TempDir();old:=filepath.Join(dir,"old.json");db:=filepath.Join(dir,"history.sqlite3")
 k:=historyKey(entry{info:"#EXTINF:-1,A",address:"https://example.test/a"})
 h:=qualityHistory{k:{Success:.8,LatencyMS:123,Samples:4,LastSeen:time.Unix(123456,0)}}
 if e:=saveHistory(old,h);e!=nil{t.Fatal(e)}
 got,e:=loadSQLiteHistory(ctx,db,old);if e!=nil||got[k].Samples!=4{t.Fatal("migration",e)}
 if e=saveSQLiteHistory(ctx,db,qualityHistory{});e!=nil{t.Fatal(e)}
 got,e=loadSQLiteHistory(ctx,db,old);if e!=nil||len(got)!=0{t.Fatal("legacy resurrected",e)}
 if e=saveSQLiteHistory(ctx,db,qualityHistory{"bad":h[k]});e==nil{t.Fatal("invalid ID accepted")}
}
