package config

import (
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "strings"
)

type Config struct {
 APIBaseURL string `json:"api_base_url,omitempty"`
 DeviceName string `json:"device_name,omitempty"`
 ProtectedRoots []string `json:"protected_roots"`
}
func Load(path string)(Config,error){
 var c Config
 b,err:=os.ReadFile(path);if errors.Is(err,os.ErrNotExist){return Config{ProtectedRoots:[]string{}},nil};if err!=nil{return c,err}
 if err:=json.Unmarshal(b,&c);err!=nil{return c,errors.New("invalid agent config")}
 if c.ProtectedRoots==nil{c.ProtectedRoots=[]string{}}
 return c,nil
}
func Save(path string,c Config)error{
 if strings.TrimSpace(path)==""{return errors.New("config path required")}
 if len(c.ProtectedRoots)>100{return errors.New("maximum 100 protected roots")}
 dir:=filepath.Dir(path);if err:=os.MkdirAll(dir,0700);err!=nil{return err}
 b,err:=json.MarshalIndent(c,"","  ");if err!=nil{return err}
 tmp:=path+".tmp";f,err:=os.OpenFile(tmp,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0600);if err!=nil{return err}
 if _,err=f.Write(b);err!=nil{f.Close();os.Remove(tmp);return err};if err=f.Sync();err!=nil{f.Close();os.Remove(tmp);return err};if err=f.Close();err!=nil{os.Remove(tmp);return err}
 if err=os.Chmod(tmp,0600);err!=nil{os.Remove(tmp);return err}
 return os.Rename(tmp,path)
}
func AddRoot(c Config,path string)(Config,error){
 if strings.TrimSpace(path)==""{return c,errors.New("root path required")}
 abs,err:=filepath.Abs(filepath.Clean(path));if err!=nil{return c,err}
 info,err:=os.Stat(abs);if err!=nil{return c,err};if !info.IsDir(){return c,errors.New("protected root must be a directory")}
 for _,existing:=range c.ProtectedRoots{if filepath.Clean(existing)==abs{return c,errors.New("protected root already configured")}}
 if len(c.ProtectedRoots)>=100{return c,errors.New("maximum 100 protected roots")}
 c.ProtectedRoots=append(c.ProtectedRoots,abs);return c,nil
}
