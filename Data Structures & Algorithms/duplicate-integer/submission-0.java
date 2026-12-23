class Solution {
    public boolean hasDuplicate(int[] nums) {
        Map<Integer, Integer> number = new HashMap<>();
        for (int num : nums) {
            if(number.containsKey(num)) {
                return true;
            }
            number.put(num,1);
        }
        return false;
    }
}