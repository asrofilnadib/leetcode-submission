func countSubstrings(s string) int {
    n, count := len(s), 0
    for center := range 2*n-1 {
        l := center / 2
        r := l + center%2
        for l >= 0 && r < n && s[l] == s[r] {
            count += 1
            l--
            r++
        }
    }
    return count
}
