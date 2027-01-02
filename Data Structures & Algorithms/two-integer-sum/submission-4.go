func twoSum(nums []int, target int) []int {
	ans := []int{0,0}
  for i:=0;i < len(nums);i+=1{
	for j:=i+1;j<len(nums);j+=1{
		if nums[i]+nums[j] == target{
			ans[0] = i
			ans[1] = j
			break
		}
	}
  }
  return ans
}
