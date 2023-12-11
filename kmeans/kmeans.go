package kmeans

import (
	"fmt"
	"math"
	"math/rand"
	ent "github.com/Vovchik333/k-means/entities"
)

func includes(clusters []ent.Cluster, val ent.Object) bool {
	attributesLen := len(val.Attributes)
	for _, cluster := range clusters {
		var count int
		for j, atr := range cluster.Center.Attributes {
			if atr == val.Attributes[j] {
				count += 1
			}
		}

		if count == attributesLen {
			return true
		}
	}

	return false
}

func findFirstCenters(k int, objects []ent.Object) []ent.Cluster {
	clusters := make([]ent.Cluster, k)
	objectsLen := len(objects)

	for i := 0; i < k; i++ {
		rndNum := rand.Intn(objectsLen)
		if i == 0 {
			clusters[i].Center = objects[rndNum]
		} else {
			if includes(clusters, objects[rndNum]) {
				i -= 1
				continue
			} 
			clusters[i].Center = objects[rndNum]
		}
		clusters[i].Name = "Cluster " + fmt.Sprint(i)
	}

	return clusters
}

func findEuclideanDistance(object *ent.Object, other *ent.Object) float64{
	var distance float64;
	atrLen := len(object.Attributes)
	for i := 0; i < atrLen; i++ {
		distance += math.Pow(other.Attributes[i] - object.Attributes[i], 2)
	}

	return math.Sqrt(distance)
}

func findNewCenters(objects *[]ent.Object) ent.Object{
	var newCenter ent.Object
	newCenter.Attributes = make([]float64, len((*objects)[0].Attributes))
	objectsLen := float64(len(*objects))

	for _, obj := range *objects {
		for j, atr := range obj.Attributes {
			newCenter.Attributes[j] += atr
		}
	}

	for i := range newCenter.Attributes {
		newCenter.Attributes[i] /= objectsLen
	}

	return newCenter
}

func addObjectsToCenter(clusters *[]ent.Cluster, objects *[]ent.Object) {
	// додаємо об'єкти до того кластера, де центр знаходиться найблище до об'єкта
	for _, obj := range *objects {
		minCluster := &(*clusters)[0]
		minDistance := findEuclideanDistance(&obj, &minCluster.Center)

		for j := range *clusters {
			temp := findEuclideanDistance(&obj, &(*clusters)[j].Center)
			if temp < minDistance {
				minDistance = temp
				minCluster = &(*clusters)[j]
			}
		}

		minCluster.Objects = append(minCluster.Objects, obj)
	}
}

func compareOldAndNewCenter(clusters *[]ent.Cluster) bool {
	// порівнюємо старі центри з новими
	count := 0
	for i := range *clusters {
		newCenter := findNewCenters(&((*clusters)[i].Objects))
		atrLen := len(newCenter.Attributes)
		countAtr := 0

		for j, atr := range (*clusters)[i].Center.Attributes {
			if atr == newCenter.Attributes[j] {
				countAtr += 1
			}
		}

		if atrLen == countAtr {
			count += 1
		}

		(*clusters)[i].Center = newCenter
	}

	// якщо попередні центри співпадають з новими, то закінчуємо кластеризацію
	return count == len(*clusters)
}

func KMeans(num int, objects []ent.Object) *[]ent.Cluster{
	if num > len(objects) {
		fmt.Println("Number of clusters should be less than or equal to the number of objects.")
		return nil
	}

	clusters := findFirstCenters(num, objects)

	for {
		addObjectsToCenter(&clusters, &objects)

		if compareOldAndNewCenter(&clusters) {
			break
		}

		for i := range clusters {
			clusters[i].Objects = make([]ent.Object, 0)
		}
	}

	return &clusters
}