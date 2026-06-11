func longestConsecutive(nums []int) int {
    // info to keep track of
    // starting point of the seq
    // info
    //   seq start
    //   length of the sequence  
    if l := len(nums); l <= 1 {
        return l
    }
    var longestSeq int
    seen := map[int]bool{}
    for _, num := range nums {
        seen[num] = true
    }

    for _, start := range nums {
        startSeq := start
        upSeq := startSeq + 1
        downSeq := startSeq - 1
        longest := 1
        
        for seen[upSeq] {
            delete(seen, upSeq)
            upSeq++
            longest++
        }
        for seen[downSeq] {
            delete(seen, downSeq)
            downSeq--
            longest++
        }
        longestSeq = max(longest, longestSeq)
    }
    return longestSeq
}
