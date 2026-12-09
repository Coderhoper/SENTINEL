package safefs
import("os";"path/filepath";"testing")
func TestQuarantineMovesRatherThanDeletes(t *testing.T){root:=t.TempDir();file:=filepath.Join(root,"important.txt");if err:=os.WriteFile(file,[]byte("keep"),0600);err!=nil{t.Fatal(err)};r,err:=NewRoots([]string{root});if err!=nil{t.Fatal(err)};target,err:=r.Quarantine("important.txt");if err!=nil{t.Fatal(err)};if _,err:=os.Stat(file);!os.IsNotExist(err){t.Fatal("source should have moved")};got,err:=os.ReadFile(target);if err!=nil{t.Fatal(err)};if string(got)!="keep"{t.Fatal("quarantined content changed")}}
