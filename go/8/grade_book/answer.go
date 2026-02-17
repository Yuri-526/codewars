package kata

func GetGrade(a,b,c int) rune {
    return rune("FFFFFFDCBAA"[(a+b+c)/30])
}

