package rbt

import (
	"math/rand"
	"sort"
	"testing"
	"time"
)

// TestNewTree tests tree creation
func TestNewTree(t *testing.T) {
	tree := NewTree()

	if !tree.IsEmpty() {
		t.Error("New tree should be empty")
	}

	if tree.Size() != 0 {
		t.Errorf("New tree size should be 0, got %d", tree.Size())
	}

	if tree.Search(1) {
		t.Error("New tree should not contain any elements")
	}
}

// TestSingleInsert tests inserting a single element
func TestSingleInsert(t *testing.T) {
	tree := NewTree()

	if !tree.Insert(10) {
		t.Error("Insert should succeed for new element")
	}

	if tree.Size() != 1 {
		t.Errorf("Tree size should be 1, got %d", tree.Size())
	}

	if !tree.Search(10) {
		t.Error("Tree should contain inserted element")
	}

	// Test root properties
	if err := tree.Validate(); err != nil {
		t.Errorf("Tree validation failed: %v", err)
	}
}

// TestDuplicateInsert tests inserting duplicate elements
func TestDuplicateInsert(t *testing.T) {
	tree := NewTree()

	if !tree.Insert(10) {
		t.Error("First insert should succeed")
	}

	if tree.Insert(10) {
		t.Error("Duplicate insert should fail")
	}

	if tree.Size() != 1 {
		t.Errorf("Tree size should remain 1, got %d", tree.Size())
	}
}

// TestMultipleInserts tests inserting multiple elements
func TestMultipleInserts(t *testing.T) {
	tree := NewTree()
	values := []int{10, 5, 15, 3, 7, 12, 18}

	for _, val := range values {
		if !tree.Insert(val) {
			t.Errorf("Insert should succeed for %d", val)
		}
	}

	if tree.Size() != len(values) {
		t.Errorf("Tree size should be %d, got %d", len(values), tree.Size())
	}

	for _, val := range values {
		if !tree.Search(val) {
			t.Errorf("Tree should contain %d", val)
		}
	}

	if err := tree.Validate(); err != nil {
		t.Errorf("Tree validation failed: %v", err)
	}
}

// TestAscendingInsert tests inserting elements in ascending order
func TestAscendingInsert(t *testing.T) {
	tree := NewTree()

	for i := 1; i <= 10; i++ {
		tree.Insert(i)
	}

	if tree.Size() != 10 {
		t.Errorf("Tree size should be 10, got %d", tree.Size())
	}

	if err := tree.Validate(); err != nil {
		t.Errorf("Tree validation failed: %v", err)
	}

	// Check if tree maintains balance (height should be reasonable)
	traversal := tree.InOrderTraversal()
	expected := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	if !slicesEqual(traversal, expected) {
		t.Errorf("In-order traversal incorrect. Got %v, expected %v", traversal, expected)
	}
}

// TestDescendingInsert tests inserting elements in descending order
func TestDescendingInsert(t *testing.T) {
	tree := NewTree()

	for i := 10; i >= 1; i-- {
		tree.Insert(i)
	}

	if tree.Size() != 10 {
		t.Errorf("Tree size should be 10, got %d", tree.Size())
	}

	if err := tree.Validate(); err != nil {
		t.Errorf("Tree validation failed: %v", err)
	}
}

// TestSingleDelete tests deleting a single element
func TestSingleDelete(t *testing.T) {
	tree := NewTree()
	tree.Insert(10)

	if !tree.Delete(10) {
		t.Error("Delete should succeed for existing element")
	}

	if tree.Size() != 0 {
		t.Errorf("Tree size should be 0 after deletion, got %d", tree.Size())
	}

	if tree.Search(10) {
		t.Error("Tree should not contain deleted element")
	}

	if !tree.IsEmpty() {
		t.Error("Tree should be empty after deleting only element")
	}
}

// TestDeleteNonExistent tests deleting non-existent elements
func TestDeleteNonExistent(t *testing.T) {
	tree := NewTree()

	if tree.Delete(10) {
		t.Error("Delete should fail for non-existent element in empty tree")
	}

	tree.Insert(5)
	tree.Insert(15)

	if tree.Delete(10) {
		t.Error("Delete should fail for non-existent element")
	}

	if tree.Size() != 2 {
		t.Errorf("Tree size should remain 2, got %d", tree.Size())
	}
}

// TestMultipleDeletes tests deleting multiple elements
func TestMultipleDeletes(t *testing.T) {
	tree := NewTree()
	values := []int{10, 5, 15, 3, 7, 12, 18, 1, 6, 8, 11, 13, 16, 20}

	// Insert all values
	for _, val := range values {
		tree.Insert(val)
	}

	// Delete every other element
	for i, val := range values {
		if i%2 == 0 {
			if !tree.Delete(val) {
				t.Errorf("Delete should succeed for %d", val)
			}
		}
	}

	// Check remaining elements
	remaining := len(values) - len(values)/2
	if tree.Size() != remaining {
		t.Errorf("Tree size should be %d, got %d", remaining, tree.Size())
	}

	if err := tree.Validate(); err != nil {
		t.Errorf("Tree validation failed after deletions: %v", err)
	}
}

// TestDeleteAllElements tests deleting all elements
func TestDeleteAllElements(t *testing.T) {
	tree := NewTree()
	values := []int{10, 5, 15, 3, 7, 12, 18}

	for _, val := range values {
		tree.Insert(val)
	}

	for _, val := range values {
		if !tree.Delete(val) {
			t.Errorf("Delete should succeed for %d", val)
		}
	}

	if !tree.IsEmpty() {
		t.Error("Tree should be empty after deleting all elements")
	}

	if tree.Size() != 0 {
		t.Errorf("Tree size should be 0, got %d", tree.Size())
	}
}

// TestMinMax tests Min and Max operations
func TestMinMax(t *testing.T) {
	tree := NewTree()

	// Test empty tree
	if _, exists := tree.Min(); exists {
		t.Error("Min should not exist in empty tree")
	}

	if _, exists := tree.Max(); exists {
		t.Error("Max should not exist in empty tree")
	}

	// Test single element
	tree.Insert(10)
	min, exists := tree.Min()
	if !exists || min != 10 {
		t.Errorf("Min should be 10, got %d (exists: %v)", min, exists)
	}

	max, exists := tree.Max()
	if !exists || max != 10 {
		t.Errorf("Max should be 10, got %d (exists: %v)", max, exists)
	}

	// Test multiple elements
	values := []int{5, 15, 3, 7, 12, 18, 1, 20}
	for _, val := range values {
		tree.Insert(val)
	}

	min, exists = tree.Min()
	if !exists || min != 1 {
		t.Errorf("Min should be 1, got %d (exists: %v)", min, exists)
	}

	max, exists = tree.Max()
	if !exists || max != 20 {
		t.Errorf("Max should be 20, got %d (exists: %v)", max, exists)
	}
}

// TestInOrderTraversal tests in-order traversal
func TestInOrderTraversal(t *testing.T) {
	tree := NewTree()

	// Test empty tree
	traversal := tree.InOrderTraversal()
	if len(traversal) != 0 {
		t.Errorf("Empty tree traversal should be empty, got %v", traversal)
	}

	// Test with elements
	values := []int{10, 5, 15, 3, 7, 12, 18, 1, 6, 8, 11, 13, 16, 20}
	for _, val := range values {
		tree.Insert(val)
	}

	traversal = tree.InOrderTraversal()
	expected := make([]int, len(values))
	copy(expected, values)
	sort.Ints(expected)

	if !slicesEqual(traversal, expected) {
		t.Errorf("In-order traversal incorrect. Got %v, expected %v", traversal, expected)
	}
}

// TestComplexOperations tests mixed insert/delete operations
func TestComplexOperations(t *testing.T) {
	tree := NewTree()

	// Insert some elements
	for i := 1; i <= 20; i++ {
		tree.Insert(i)
	}

	// Delete some elements
	for i := 5; i <= 15; i += 2 {
		tree.Delete(i)
	}

	// Insert some new elements
	for i := 21; i <= 25; i++ {
		tree.Insert(i)
	}

	// Validate tree properties
	if err := tree.Validate(); err != nil {
		t.Errorf("Tree validation failed: %v", err)
	}

	// Check specific elements
	shouldExist := []int{1, 2, 3, 4, 6, 8, 10, 12, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25}
	shouldNotExist := []int{5, 7, 9, 11, 13, 15}

	for _, val := range shouldExist {
		if !tree.Search(val) {
			t.Errorf("Tree should contain %d", val)
		}
	}

	for _, val := range shouldNotExist {
		if tree.Search(val) {
			t.Errorf("Tree should not contain %d", val)
		}
	}
}

// TestRandomOperations tests with random data
func TestRandomOperations(t *testing.T) {
	tree := NewTree()
	rand.Seed(time.Now().UnixNano())

	inserted := make(map[int]bool)
	numOps := 1000

	for i := 0; i < numOps; i++ {
		val := rand.Intn(numOps)

		if rand.Float32() < 0.7 { // 70% inserts, 30% deletes
			if tree.Insert(val) {
				inserted[val] = true
			}
		} else {
			if tree.Delete(val) {
				delete(inserted, val)
			}
		}

		// Validate tree occasionally
		if i%100 == 0 {
			if err := tree.Validate(); err != nil {
				t.Fatalf("Tree validation failed at operation %d: %v", i, err)
			}

			if tree.Size() != len(inserted) {
				t.Fatalf("Size mismatch at operation %d: tree=%d, map=%d", i, tree.Size(), len(inserted))
			}
		}
	}

	// Final validation
	if err := tree.Validate(); err != nil {
		t.Errorf("Final tree validation failed: %v", err)
	}

	if tree.Size() != len(inserted) {
		t.Errorf("Final size mismatch: tree=%d, map=%d", tree.Size(), len(inserted))
	}

	// Check all elements
	for val := range inserted {
		if !tree.Search(val) {
			t.Errorf("Tree should contain %d", val)
		}
	}
}

// TestLargeDataset tests performance with large dataset
func TestLargeDataset(t *testing.T) {
	tree := NewTree()
	n := 10000

	// Insert elements
	for i := 0; i < n; i++ {
		if !tree.Insert(i) {
			t.Errorf("Insert failed for %d", i)
		}
	}

	if tree.Size() != n {
		t.Errorf("Tree size should be %d, got %d", n, tree.Size())
	}

	// Validate tree
	if err := tree.Validate(); err != nil {
		t.Errorf("Large dataset validation failed: %v", err)
	}

	// Test search performance
	for i := 0; i < 1000; i++ {
		val := rand.Intn(n)
		if !tree.Search(val) {
			t.Errorf("Tree should contain %d", val)
		}
	}

	// Test min/max
	min, exists := tree.Min()
	if !exists || min != 0 {
		t.Errorf("Min should be 0, got %d (exists: %v)", min, exists)
	}

	max, exists := tree.Max()
	if !exists || max != n-1 {
		t.Errorf("Max should be %d, got %d (exists: %v)", n-1, max, exists)
	}
}

// TestEdgeCases tests various edge cases
func TestEdgeCases(t *testing.T) {
	tree := NewTree()

	// Test with negative numbers
	negatives := []int{-10, -5, -15, -3, -7}
	for _, val := range negatives {
		tree.Insert(val)
	}

	min, _ := tree.Min()
	max, _ := tree.Max()

	if min != -15 || max != -3 {
		t.Errorf("Min/Max with negatives incorrect: min=%d, max=%d", min, max)
	}

	// Test with zero
	tree.Insert(0)
	max, _ = tree.Max()
	if max != 0 {
		t.Errorf("Max should be 0 after inserting zero, got %d", max)
	}

	if err := tree.Validate(); err != nil {
		t.Errorf("Validation failed with negative numbers: %v", err)
	}
}

// BenchmarkInsert benchmarks insertion performance
func BenchmarkInsert(b *testing.B) {
	tree := NewTree()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Insert(i)
	}
}

// BenchmarkSearch benchmarks search performance
func BenchmarkSearch(b *testing.B) {
	tree := NewTree()
	n := 100000

	// Populate tree
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Search(i % n)
	}
}

// BenchmarkDelete benchmarks deletion performance
func BenchmarkDelete(b *testing.B) {
	// Populate tree
	tree := NewTree()
	for i := 0; i < b.N; i++ {
		tree.Insert(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Delete(i)
	}
}

// BenchmarkRandomOperations benchmarks mixed operations
func BenchmarkRandomOperations(b *testing.B) {
	tree := NewTree()
	rand.Seed(42) // Fixed seed for reproducibility

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		val := rand.Intn(b.N)
		if rand.Float32() < 0.5 {
			tree.Insert(val)
		} else {
			tree.Delete(val)
		}
	}
}

// Helper function to compare slices
func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestString tests the string representation
func TestString(t *testing.T) {
	tree := NewTree()

	// Empty tree
	str := tree.String()
	if str != "Empty tree" {
		t.Errorf("Empty tree string should be 'Empty tree', got '%s'", str)
	}

	// Non-empty tree
	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(15)

	str = tree.String()
	if len(str) == 0 {
		t.Error("Non-empty tree string should not be empty")
	}

	// Should contain all elements in string representation
	if !contains(str, "5") || !contains(str, "10") || !contains(str, "15") {
		t.Errorf("String representation should contain all elements: %s", str)
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			contains(s[1:], substr) ||
			(len(s) > 0 && s[:len(s)-1] != s && contains(s[:len(s)-1], substr)))
}

// TestValidateProperties tests the validation function thoroughly
func TestValidateProperties(t *testing.T) {
	tree := NewTree()

	// Empty tree should be valid
	if err := tree.Validate(); err != nil {
		t.Errorf("Empty tree should be valid: %v", err)
	}

	// Single node tree should be valid
	tree.Insert(10)
	if err := tree.Validate(); err != nil {
		t.Errorf("Single node tree should be valid: %v", err)
	}

	// Complex tree should be valid
	values := []int{50, 25, 75, 10, 30, 60, 80, 5, 15, 27, 35}
	for _, val := range values {
		tree.Insert(val)
		if err := tree.Validate(); err != nil {
			t.Errorf("Tree should be valid after inserting %d: %v", val, err)
		}
	}

	// Tree should remain valid after deletions
	for i := 0; i < len(values)/2; i++ {
		tree.Delete(values[i])
		if err := tree.Validate(); err != nil {
			t.Errorf("Tree should be valid after deleting %d: %v", values[i], err)
		}
	}
}
