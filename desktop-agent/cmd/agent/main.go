package main

import (
 "flag"
 "fmt"
 "os"
 "path/filepath"

 "github.com/coderhoper/sentinel/desktop-agent/internal/config"
 "github.com/coderhoper/sentinel/desktop-agent/internal/safefs"
 "github.com/coderhoper/sentinel/desktop-agent/internal/status"
)

const version="0.2.0-dev"
func main(){
 showVersion:=flag.Bool("version",false,"print agent version")
 configPath:=flag.String("config","","path to local agent configuration")
 addRoot:=flag.String("add-protected-root","","explicitly enroll a local directory for future file operations")
 listRoots:=flag.Bool("list-protected-roots",false,"list locally enrolled protected roots")
 check:=flag.Bool("check",false,"validate local configuration and protected roots")
 flag.Parse()
 if *showVersion{fmt.Printf("Sentinel Agent %s (%s)\n",version,status.Collect(version).Platform);return}
 path:=*configPath
 if path==""{home,err:=os.UserHomeDir();if err!=nil{fatal(err)};path=filepath.Join(home,".sentinel","agent.json")}
 cfg,err:=config.Load(path);if err!=nil{fatal(err)}
 if *addRoot!=""{cfg,err=config.AddRoot(cfg,*addRoot);if err!=nil{fatal(err)};if err=config.Save(path,cfg);err!=nil{fatal(err)};fmt.Println("Protected root enrolled locally. No files have been read or uploaded.");return}
 if *listRoots{for _,root:=range cfg.ProtectedRoots{fmt.Println(root)};if len(cfg.ProtectedRoots)==0{fmt.Println("No protected roots enrolled.")};return}
 if *check{if len(cfg.ProtectedRoots)==0{fmt.Println("Configuration valid; no protected roots enrolled.");return};if _,err=safefs.NewRoots(cfg.ProtectedRoots);err!=nil{fatal(err)};fmt.Printf("Configuration valid; %d protected root(s) accessible.\n",len(cfg.ProtectedRoots));return}
 snap:=status.Collect(version)
 fmt.Printf("Sentinel Agent %s\nPlatform: %s/%s\nHostname: %s\nProtected roots: %d\nConfig: %s\n",version,snap.Platform,snap.Architecture,snap.Hostname,len(cfg.ProtectedRoots),path)
 fmt.Println("Offline foundation only: no network listener, remote shell, or file transfer is enabled.")
}
func fatal(err error){fmt.Fprintln(os.Stderr,"sentinel-agent:",err);os.Exit(1)}
