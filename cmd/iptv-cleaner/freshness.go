package main

import (
 "errors"
 "os"
 "time"
)

func freshSnapshot(modified, now time.Time, maxAge time.Duration) bool {
 return maxAge>0 && !modified.After(now.Add(time.Minute)) && now.Sub(modified)<=maxAge
}

// An invalidation marker survives restarts and prevents serving a known failed
// generation. A fresh publication removes it only after its atomic rename.
func invalidated(path string, modified time.Time) bool {
 _,err:=os.Stat(path+".invalid")
 return !errors.Is(err,os.ErrNotExist)
}

func invalidateSnapshot(path string) error {
 f,err:=os.OpenFile(path+".invalid",os.O_CREATE|os.O_WRONLY|os.O_TRUNC,0600)
 if err!=nil{return err}
 if err=f.Sync();err!=nil{f.Close();return err}
 return f.Close()
}
