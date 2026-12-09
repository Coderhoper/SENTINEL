package safefs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveAllowsContainedPathAndRejectsTraversal(t *testing.T) {
	root:=t.TempDir(); r,err:=NewRoots([]string{root}); if err!=nil {t.Fatal(err)}
	got,err:=r.Resolve("reports/today.txt"); if err!=nil {t.Fatal(err)}
	if got!=filepath.Join(root,"reports","today.txt") {t.Fatalf("unexpected path %q",got)}
	if _,err=r.Resolve("../outside.txt"); err==nil {t.Fatal("traversal accepted")}
	if _,err=r.Resolve(filepath.Join(root,"secret.txt")); err==nil {t.Fatal("absolute path accepted")}
}

func TestResolveRejectsSymlinkEscape(t *testing.T) {
	root:=t.TempDir(); outside:=t.TempDir()
	if err:=os.Symlink(outside,filepath.Join(root,"link")); err!=nil {t.Skipf("symlinks unavailable: %v",err)}
	r,err:=NewRoots([]string{root}); if err!=nil {t.Fatal(err)}
	if _,err=r.Resolve(filepath.Join("link","secret.txt")); err==nil {t.Fatal("symlink traversal accepted")}
}
