package safefs
import("errors";"os";"path/filepath";"time")
// Quarantine moves a selected file or directory into a sibling quarantine directory. It never permanently deletes data.
func(r *Roots)Quarantine(relative string)(string,error){
 source,err:=r.Resolve(relative);if err!=nil{return "",err}
 info,err:=os.Lstat(source);if err!=nil{return "",err};if info.Mode()&os.ModeSymlink!=0{return "",errors.New("refusing to quarantine a symbolic link")}
 root:=r.containingRoot(source);if root==""{return "",errors.New("source root not found")}
 qdir:=filepath.Join(root,".sentinel-quarantine");if err:=os.MkdirAll(qdir,0700);err!=nil{return "",err}
 target:=filepath.Join(qdir,filepath.Base(source)+"-"+time.Now().UTC().Format("20060102T150405.000000000"))
 if err:=os.Rename(source,target);err!=nil{return "",err};return target,nil
}
func(r *Roots)containingRoot(path string)string{for _,root:=range r.paths{rel,err:=filepath.Rel(root,path);if err==nil&&rel!=".."&&rel!="."&&!filepath.IsAbs(rel)&&len(rel)>0&&rel[:min(2,len(rel))]!=".."{return root}};return ""}
