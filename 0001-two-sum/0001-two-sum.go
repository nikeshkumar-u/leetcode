func twoSum(nums []int, target int) []int {
    
    for i:=0;i<len(nums);i++{
        for j:=i+1;j<len(nums);j++{
            num:=nums[i]+nums[j]
            if num == target{
                return []int{i,j}
            }
        }
    }
    return nil
}