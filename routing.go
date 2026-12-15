package main

import (
 "container/heap"
 "fmt"
 "math"
)

type Edge struct { To int; Minutes float64 }
type Graph [][]Edge
type visit struct { node int; distance float64 }
type frontier []visit
func (f frontier) Len() int { return len(f) }
func (f frontier) Less(i,j int) bool { return f[i].distance < f[j].distance }
func (f frontier) Swap(i,j int) { f[i],f[j]=f[j],f[i] }
func (f *frontier) Push(x any) { *f=append(*f,x.(visit)) }
func (f *frontier) Pop() any { a:=*f; x:=a[len(a)-1]; *f=a[:len(a)-1]; return x }

// Distances returns shortest travel times from source; unreachable nodes have +Inf.
func (g Graph) Distances(source int)([]float64,error){
 if source<0||source>=len(g){return nil,fmt.Errorf("invalid source")}
 for _,edges:=range g{for _,e:=range edges{if e.To<0||e.To>=len(g)||e.Minutes<0||math.IsNaN(e.Minutes)||math.IsInf(e.Minutes,0){return nil,fmt.Errorf("invalid edge")}}}
 d:=make([]float64,len(g));for i:=range d{d[i]=math.Inf(1)};d[source]=0
 q:=&frontier{{source,0}};heap.Init(q)
 for q.Len()>0{v:=heap.Pop(q).(visit);if v.distance!=d[v.node]{continue};for _,e:=range g[v.node]{x:=v.distance+e.Minutes;if math.IsInf(x,0){return nil,fmt.Errorf("distance overflow")};if x<d[e.To]{d[e.To]=x;heap.Push(q,visit{e.To,x})}}}
 return d,nil
}
