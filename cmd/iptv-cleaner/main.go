package main

import (
 "bufio"
 "fmt"
 "io"
 "net/url"
 "os"
 "strings"
)

type entry struct { info, address string; options []string }

func parse(r io.Reader) ([]entry, error) { return parsePlaylist(r,false) }

func parsePlaylist(r io.Reader, skipUnsupported bool) ([]entry, error) {
 s := bufio.NewScanner(r)
 s.Buffer(make([]byte, 64*1024), 1024*1024)
 var entries []entry
 var pending *entry
 header := false
 for s.Scan() {
  line := strings.TrimSpace(strings.TrimPrefix(s.Text(), "\uFEFF"))
  if line == "" { continue }
  if !header {
   if line != "#EXTM3U" && !strings.HasPrefix(line, "#EXTM3U ") { return nil, fmt.Errorf("missing M3U header") }
   header = true
   continue
  }
  if strings.HasPrefix(line, "#EXT-X-") { return nil, fmt.Errorf("HLS media/master playlist is not an IPTV channel list") }
  if strings.HasPrefix(line, "#EXTINF:") {
   if pending != nil { return nil, fmt.Errorf("missing stream URL") }
   pending = &entry{info:line}
   continue
  }
  if strings.HasPrefix(line, "#") {
   if pending != nil { pending.options = append(pending.options,line) }
   continue
  }
  if pending == nil { return nil, fmt.Errorf("stream URL without EXTINF") }
  u, err := url.Parse(line)
  if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
   if skipUnsupported {pending=nil;continue}
   return nil, fmt.Errorf("only absolute HTTP(S) streams are supported in this prototype")
  }
  pending.address = line
  entries = append(entries,*pending)
  pending = nil
 }
 if err := s.Err(); err != nil { return nil, err }
 if !header || pending != nil { return nil, fmt.Errorf("incomplete M3U") }
 return entries,nil
}

func merge(inputs []io.Reader, w io.Writer) error {
 var entries []entry
 seen := map[string]bool{}
 for _, r := range inputs {
  parsed, err := parse(r)
  if err != nil { return err }
  for _, e := range parsed {
   key := strings.Join(append([]string{e.info}, append(e.options,e.address)...),"\n")
   if !seen[key] { seen[key] = true; entries = append(entries,e) }
  }
 }
 if len(entries)==0 { return fmt.Errorf("no channel entries") }
 b := bufio.NewWriter(w)
 if _,err := fmt.Fprintln(b,"#EXTM3U"); err != nil { return err }
 for _,e := range entries {
  if _,err := fmt.Fprintln(b,e.info); err != nil { return err }
  for _,o := range e.options { if _,err := fmt.Fprintln(b,o); err != nil { return err } }
  if _,err := fmt.Fprintln(b,e.address); err != nil { return err }
 }
 return b.Flush()
}

func run(args []string, out io.Writer) error {
 if len(args)==0 { return fmt.Errorf("usage: iptv-cleaner INPUT.m3u [INPUT2.m3u ...]") }
 var inputs []io.Reader
 for _,path := range args {
  f,err := os.Open(path)
  if err != nil { return err }
  defer f.Close()
  inputs = append(inputs,f)
 }
 return merge(inputs,out)
}

func main() {
 if len(os.Args)>1 && os.Args[1]=="serve" {
  if len(os.Args)!=3 { fmt.Fprintln(os.Stderr,"usage: iptv-cleaner serve CONFIG.json"); os.Exit(1) }
  if err:=serve(os.Args[2]); err!=nil {fmt.Fprintln(os.Stderr,"service startup failed; check config, dependencies and listener");os.Exit(1)}
  return
 }
 if err := run(os.Args[1:],os.Stdout); err != nil {
  fmt.Fprintln(os.Stderr,err)
  os.Exit(1)
 }
}
