package main
import("testing";"math")
func TestDistances(t *testing.T){g:=Graph{{{1,8},{2,2}},nil,{{1,3}},nil};d,e:=g.Distances(0);if e!=nil||d[1]!=5||!math.IsInf(d[3],1){t.Fatal(d,e)}}
func TestInvalidEdge(t *testing.T){if _,e:=(Graph{{{0,-1}}}).Distances(0);e==nil{t.Fatal("negative edge accepted")}}
