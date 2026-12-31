func createCharFreqArr(s string) [26]int{
	i:=0
	var charArr [26]int
	for i < len(s){
		if charArr[s[i] - 'a'] != 0{
			charArr[s[i] - 'a']+=1
		}else{
			charArr[s[i]-'a'] = 1
		}
		i+=1

	}
	return charArr
}
func isAnagram(s string, t string) bool {
	if len(s) != len(t){
		return false
	}

	charsOfs := createCharFreqArr(s)
	charsOft := createCharFreqArr(t)

	j:=0
	for j <len(charsOfs){
		if charsOfs[j] != charsOft[j]{
			return false
		}
		j+=1
	}

	return true

}
