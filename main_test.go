package main
import "testing"
func TestMovement(t *testing.T){z:=[]Zone{{12,10},{3,10}};r,e:=Simulate(z,0,1,2,4);if e!=nil||r.Served!=15||r.Waiting!=5||r.Cost!=8||z[0].Vehicles!=12{t.Fatal(r,e)}}
func TestInvalid(t *testing.T){if _,e:=Simulate([]Zone{{1,1},{0,1}},0,1,2,1);e==nil{t.Fatal("expected error")}}
