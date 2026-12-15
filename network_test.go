package main
import "testing"
func TestBacklog(t *testing.T){n:=Network{[]Zone{{3,0},{1,0}},[][]bool{{false,true},{true,false}}};r,e:=n.Run([]Interval{{[]int{1,5},nil},{[]int{0,0},[]Move{{0,1,2}}}});if e!=nil||len(r)!=2||r[0].Backlog!=4||r[1].Backlog!=1||r[1].Served!=3{t.Fatal(r,e)}}
func TestDisconnected(t *testing.T){n:=Network{[]Zone{{3,0},{1,0}},[][]bool{{false,false},{false,false}}};if _,e:=n.Run([]Interval{{[]int{0,0},[]Move{{0,1,1}}}});e==nil{t.Fatal("expected disconnected road error")}}
