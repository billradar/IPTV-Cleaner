package main

import (
 "bytes"
 "io"
 "strings"
 "testing"
)

func TestMerge(t *testing.T) {
 a := "#EXTM3U\n#EXTINF:-1,A\nhttps://example.test/a\n"
 b := a+"#EXTINF:-1,A\nhttps://example.test/backup\n"
 var out bytes.Buffer
 if err := merge([]io.Reader{strings.NewReader(a),strings.NewReader(b)},&out); err != nil { t.Fatal(err) }
 if out.String()!=b { t.Fatalf("unexpected output: %q",out.String()) }
}

func TestRejectHLSAndIncomplete(t *testing.T) {
 for _,s := range []string{"#EXTM3U\n#EXT-X-TARGETDURATION:6\n","#EXTM3U\n#EXTINF:-1,A\n","invalid"} {
  var out bytes.Buffer
  if err:=merge([]io.Reader{strings.NewReader(s)},&out); err==nil || out.Len()!=0 { t.Fatalf("invalid playlist accepted: %q",s) }
 }
}

func TestPreserveOptions(t *testing.T) {
 s := "#EXTM3U\n#EXTINF:-1,A\n#EXTVLCOPT:http-user-agent=Example\nhttps://example.test/a\n"
 var out bytes.Buffer
 if err:=merge([]io.Reader{strings.NewReader(s)},&out); err!=nil || out.String()!=s { t.Fatalf("options lost: %v %q",err,out.String()) }
}
