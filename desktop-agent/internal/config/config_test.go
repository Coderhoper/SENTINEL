package config
import("os";"path/filepath";"testing")
func TestSaveLoadAndAddRoot(t *testing.T){
 base:=t.TempDir();root:=filepath.Join(base,"documents");if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 c,err:=AddRoot(Config{},root);if err!=nil{t.Fatal(err)}
 path:=filepath.Join(base,"config","agent.json");if err:=Save(path,c);err!=nil{t.Fatal(err)}
 loaded,err:=Load(path);if err!=nil{t.Fatal(err)};if len(loaded.ProtectedRoots)!=1||loaded.ProtectedRoots[0]!=root{t.Fatalf("unexpected config: %#v",loaded)}
 if err:=Save(path,loaded);err!=nil{t.Fatal(err)}
 if _,err:=AddRoot(loaded,root);err==nil{t.Fatal("duplicate root accepted")}
}
func TestAddRootRequiresDirectory(t *testing.T){f:=filepath.Join(t.TempDir(),"file");if err:=os.WriteFile(f,[]byte("x"),0600);err!=nil{t.Fatal(err)};if _,err:=AddRoot(Config{},f);err==nil{t.Fatal("file accepted as protected root")}}
