package main
import("testing";"math")
func TestCostOverflow(t *testing.T){if _,e:=Simulate([]Zone{{2,0},{0,0}},0,1,2,math.MaxFloat64);e==nil{t.Fatal("overflow accepted")}}
