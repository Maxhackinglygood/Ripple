package main
import("fmt";"math")
type Zone struct { Vehicles, Demand int }
type Result struct { Served, Waiting int; Cost float64 }
func Simulate(z []Zone, from,to,n int, cost float64)(Result,error){
 if from<0||to<0||from>=len(z)||to>=len(z)||from==to||n<0||cost<0||math.IsNaN(cost)||math.IsInf(cost,0){return Result{},fmt.Errorf("invalid movement")}
 z=append([]Zone(nil),z...)
 for _,v:=range z {if v.Vehicles<0||v.Demand<0{return Result{},fmt.Errorf("negative zone counts")}}
 if n>z[from].Vehicles{return Result{},fmt.Errorf("insufficient vehicles")}
 z[from].Vehicles-=n;z[to].Vehicles+=n
 r:=Result{Cost:float64(n)*cost}
 if math.IsInf(r.Cost,0){return Result{},fmt.Errorf("cost overflow")} 
 for _,v:=range z {s:=v.Vehicles;if s>v.Demand{s=v.Demand};r.Served+=s;r.Waiting+=v.Demand-s}
 return r,nil
}
func main(){z:=[]Zone{{12,10},{3,10},{8,5}};for _,n:=range []int{0,2,5}{r,e:=Simulate(z,0,1,n,4);fmt.Println(n,r,e)}}
