func hasDuplicate(nums []int) bool {
   m := make(map[int]int)
   i := 0
   for i < len(nums){
	_,ok := m[nums[i]]
	if ok {
		return true
	}else{
		m[nums[i]]+=1
	}
	i+=1
   } 
   return false
}
