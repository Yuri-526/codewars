package kata

func GetSize(w,h,d int) [2]int {
  v := [2]int{2*(d*w+w*h+h*d),(w*h*d)}
  return v
}

