package safefs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Roots struct { paths []string }

func NewRoots(paths []string) (*Roots,error) {
	if len(paths)==0 { return nil,errors.New("at least one protected root is required") }
	out:=make([]string,0,len(paths))
	for _,p:=range paths {
		abs,err:=filepath.Abs(filepath.Clean(p)); if err!=nil{return nil,err}
		info,err:=os.Stat(abs); if err!=nil{return nil,err}; if !info.IsDir(){return nil,errors.New("protected root must be a directory")}
		out=append(out,abs)
	}
	return &Roots{paths:out},nil
}

func (r *Roots) Resolve(relative string) (string,error) {
	if r==nil || len(r.paths)==0 { return "",errors.New("no protected roots configured") }
	if strings.TrimSpace(relative)=="" || filepath.IsAbs(relative) { return "",errors.New("path must be relative") }
	clean:=filepath.Clean(relative)
	if clean=="." || clean==".." || strings.HasPrefix(clean,".."+string(filepath.Separator)) { return "",errors.New("path traversal rejected") }
	for _,root:=range r.paths {
		candidate:=filepath.Join(root,clean)
		rel,err:=filepath.Rel(root,candidate); if err!=nil || rel==".." || strings.HasPrefix(rel,".."+string(filepath.Separator)) { continue }
		// Reject symlinks in every existing path component, including the final target.
		cur:=root; safe:=true
		parts:=strings.Split(clean,string(filepath.Separator))
		for _,part:=range parts {
			if part=="" || part=="." { continue }; cur=filepath.Join(cur,part)
			fi,err:=os.Lstat(cur); if err!=nil { if os.IsNotExist(err) { break }; return "",err }
			if fi.Mode()&os.ModeSymlink!=0 { safe=false; break }
		}
		if safe { return candidate,nil }
	}
	return "",errors.New("path is outside protected roots or traverses a symlink")
}
