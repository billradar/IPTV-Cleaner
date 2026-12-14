package main

import (
 "encoding/xml"
 "strings"
 "testing"
 "time"
)

func TestEPGMerge(t *testing.T){
 raw:=`<tv><channel id="cctv1"><display-name>CCTV1</display-name></channel><programme channel="cctv1" start="20261214090000 +0800" stop="20261214100000 +0800"><title>News</title></programme><programme channel="cctv1" start="20261213090000 +0800" stop="20261213100000 +0800"><title>Expired</title></programme></tv>`
 g,e:=readGuide([]byte(raw));if e!=nil{t.Fatal(e)}
 es:=[]entry{{info:"#EXTINF:-1 tvg-id=\"CCTV1\",CCTV-1"}}
 out:=mergeGuides([]guide{g,g},es,time.Date(2026,12,14,1,30,0,0,time.UTC))
 if len(out.Channels)!=1||len(out.Programmes)!=1||out.Programmes[0].Channel!="CCTV1"{t.Fatal("bad mapping or deduplication")}
 b,e:=xml.Marshal(out);if e!=nil||!strings.Contains(string(b),"<title>News</title>"){t.Fatal("lost programme content",e)}
}
