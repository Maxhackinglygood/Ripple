package main
import "fmt"
type Network struct { Zones []Zone; Roads [][]bool }
type Move struct { From, To, Count int }
type Interval struct { Demand []int; Moves []Move }
type Report struct { Served, Backlog, Relocations int }
// Run carries unmet demand forward; vehicles return to availability each interval.
func (n Network) Run(intervals []Interval)([]Report,error){
 z:=append([]Zone(nil),n.Zones...); k:=len(z)
 if k==0||len(n.Roads)!=k{return nil,fmt.Errorf("invalid network")}
 for i,v:=range z{if len(n.Roads[i])!=k||v.Vehicles<0||v.Demand<0{return nil,fmt.Errorf("invalid zone")}}
 out:=make([]Report,0,len(intervals))
 for _,step:=range intervals{
 if len(step.Demand)!=k{return nil,fmt.Errorf("invalid demand dimensions")}
 r:=Report{}
 for _,m:=range step.Moves{if m.From<0||m.To<0||m.From>=k||m.To>=k||m.From==m.To||m.Count<0||!n.Roads[m.From][m.To]||m.Count>z[m.From].Vehicles{return nil,fmt.Errorf("invalid relocation")};z[m.From].Vehicles-=m.Count;z[m.To].Vehicles+=m.Count;r.Relocations+=m.Count}
 for i,d:=range step.Demand{if d<0{return nil,fmt.Errorf("negative demand")};z[i].Demand+=d;s:=z[i].Vehicles;if s>z[i].Demand{s=z[i].Demand};z[i].Demand-=s;r.Served+=s;r.Backlog+=z[i].Demand}
 out=append(out,r)
 };return out,nil
}
