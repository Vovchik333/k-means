package main

import (
	"fmt"
	ent "github.com/Vovchik333/k-means/entities"
	km "github.com/Vovchik333/k-means/kmeans"
)

func printClusters(clusters *[]ent.Cluster) {
	for _, cluster := range *clusters {
		fmt.Printf("Name: %s\n", cluster.Name)
		fmt.Printf("Center: %.5f\n", cluster.Center)
		fmt.Println("Objects:")
		for _, obj := range cluster.Objects {
			fmt.Printf("%.5f\n", obj)
		}
		fmt.Println()
	}
}

func main() {
	objs := []ent.Object{
		{Attributes: []float64{45, 10}}, 
		{Attributes: []float64{60, 20}}, 
		{Attributes: []float64{35, 5}},
		{Attributes: []float64{25, 1.5}}, 
		{Attributes: []float64{28, 6}}, 
		{Attributes: []float64{55, 15}},
		{Attributes: []float64{30, 2}}, 
		{Attributes: []float64{50, 16}}, 
	}

	clusters := km.KMeans(2, objs)
	if clusters == nil {
		return
	}

	printClusters(clusters)
}