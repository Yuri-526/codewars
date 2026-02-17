package kata

func CountPositivesSumNegatives(numbers []int) {

  if numbers == nil || len(numbers) == 0 {
    return []int{}
  }

  res := []int{0,0}
  
  for _, n := range numbers {
    
    if n > 0 {
      res[0] += 1
    } else {
      res[1] += n
    }

  }
  
  return res
}
