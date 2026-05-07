package lasagna

const OvenTime int = 40

func RemainingOvenTime(actualMinutesInOven int) int {
    var remainingOvenTime int = OvenTime - actualMinutesInOven
    return remainingOvenTime
}

func PreparationTime(numberOfLayers int) int {
    var preparationTime int = numberOfLayers * 2
    return preparationTime
}

func ElapsedTime(numberOfLayers int, actualMinutesInOven int) int {
    var preparationTime int = numberOfLayers * 2 
    elapsedTime := preparationTime + actualMinutesInOven 
    return elapsedTime
}

func main() {
    actualMinutesInOven := 30
    numberOfLayers := 1

    RemainingOvenTime(actualMinutesInOven)
    PreparationTime(numberOfLayers)
    ElapsedTime(numberOfLayers, actualMinutesInOven)
}
