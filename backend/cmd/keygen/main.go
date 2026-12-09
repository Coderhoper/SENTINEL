package main

import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "flag"
 "fmt"
 "os"
 "path/filepath"
)

func main(){
 out:=flag.String("out","sentinel-command-signing.key","private key output file")
 flag.Parse()
 if _,err:=os.Stat(*out);err==nil{fmt.Fprintln(os.Stderr,"refusing to overwrite existing key file");os.Exit(1)}
 _,private,err:=ed25519.GenerateKey(rand.Reader);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if err:=os.MkdirAll(filepath.Dir(*out),0700);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if err:=os.WriteFile(*out,[]byte(base64.StdEncoding.EncodeToString(private)),0600);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 fmt.Printf("Private signing key written to %s (keep it secret).\n",*out)
 fmt.Printf("Public verification key: %s\n",base64.StdEncoding.EncodeToString(private.Public().(ed25519.PublicKey)))
}
