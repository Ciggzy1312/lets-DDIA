package rbt

import "fmt"

type Color bool

const (
	RED   Color = false
	BLACK Color = true
)

type Node struct {
	val    int
	left   *Node
	right  *Node
	parent *Node
	color  Color
}

type Tree struct {
	root *Node
	nil  *Node // Sentinel node for cleaner nil handling
	size int
}

// NewTree creates a new empty red-black tree
func NewTree() *Tree {
	nilNode := &Node{color: BLACK}
	return &Tree{
		root: nilNode,
		nil:  nilNode,
		size: 0,
	}
}

// Size returns the number of nodes in the tree
func (t *Tree) Size() int {
	return t.size
}

// IsEmpty returns true if the tree is empty
func (t *Tree) IsEmpty() bool {
	return t.size == 0
}

// Search returns true if key exists in the tree
func (t *Tree) Search(key int) bool {
	return t.searchNode(key) != t.nil
}

// searchNode returns the node with the given key, or nil sentinel if not found
func (t *Tree) searchNode(key int) *Node {
	curr := t.root
	for curr != t.nil {
		if key < curr.val {
			curr = curr.left
		} else if key > curr.val {
			curr = curr.right
		} else {
			return curr
		}
	}
	return t.nil
}

// Insert adds a new key to the tree. Returns true if inserted, false if key already exists
func (t *Tree) Insert(key int) bool {
	newNode := &Node{
		val:    key,
		left:   t.nil,
		right:  t.nil,
		parent: t.nil,
		color:  RED,
	}

	// Handle empty tree
	if t.root == t.nil {
		t.root = newNode
		newNode.color = BLACK
		t.size++
		return true
	}

	// Find insertion point
	var parent *Node
	curr := t.root
	for curr != t.nil {
		parent = curr
		if key < curr.val {
			curr = curr.left
		} else if key > curr.val {
			curr = curr.right
		} else {
			return false // Key already exists
		}
	}

	// Insert new node
	newNode.parent = parent
	if key < parent.val {
		parent.left = newNode
	} else {
		parent.right = newNode
	}

	t.size++
	t.fixInsert(newNode)
	return true
}

// fixInsert maintains red-black tree properties after insertion
func (t *Tree) fixInsert(z *Node) {
	for z.parent.color == RED {
		if z.parent == z.parent.parent.left {
			y := z.parent.parent.right // Uncle
			if y.color == RED {
				// Case 1: Uncle is red
				z.parent.color = BLACK
				y.color = BLACK
				z.parent.parent.color = RED
				z = z.parent.parent
			} else {
				if z == z.parent.right {
					// Case 2: Uncle is black, z is right child
					z = z.parent
					t.rotateLeft(z)
				}
				// Case 3: Uncle is black, z is left child
				z.parent.color = BLACK
				z.parent.parent.color = RED
				t.rotateRight(z.parent.parent)
			}
		} else {
			y := z.parent.parent.left // Uncle
			if y.color == RED {
				// Case 1: Uncle is red (symmetric)
				z.parent.color = BLACK
				y.color = BLACK
				z.parent.parent.color = RED
				z = z.parent.parent
			} else {
				if z == z.parent.left {
					// Case 2: Uncle is black, z is left child (symmetric)
					z = z.parent
					t.rotateRight(z)
				}
				// Case 3: Uncle is black, z is right child (symmetric)
				z.parent.color = BLACK
				z.parent.parent.color = RED
				t.rotateLeft(z.parent.parent)
			}
		}
	}
	t.root.color = BLACK
}

// Delete removes a key from the tree. Returns true if deleted, false if key not found
func (t *Tree) Delete(key int) bool {
	z := t.searchNode(key)
	if z == t.nil {
		return false
	}

	var x *Node
	y := z
	yOriginalColor := y.color

	if z.left == t.nil {
		x = z.right
		t.transplant(z, z.right)
	} else if z.right == t.nil {
		x = z.left
		t.transplant(z, z.left)
	} else {
		y = t.minimum(z.right) // Successor
		yOriginalColor = y.color
		x = y.right

		if y.parent == z {
			x.parent = y
		} else {
			t.transplant(y, y.right)
			y.right = z.right
			y.right.parent = y
		}

		t.transplant(z, y)
		y.left = z.left
		y.left.parent = y
		y.color = z.color
	}

	t.size--

	if yOriginalColor == BLACK {
		t.fixDelete(x)
	}

	return true
}

// transplant replaces subtree u with subtree v
func (t *Tree) transplant(u, v *Node) {
	if u.parent == t.nil {
		t.root = v
	} else if u == u.parent.left {
		u.parent.left = v
	} else {
		u.parent.right = v
	}
	v.parent = u.parent
}

// fixDelete maintains red-black tree properties after deletion
func (t *Tree) fixDelete(x *Node) {
	for x != t.root && x.color == BLACK {
		if x == x.parent.left {
			w := x.parent.right // Sibling
			if w.color == RED {
				// Case 1: Sibling is red
				w.color = BLACK
				x.parent.color = RED
				t.rotateLeft(x.parent)
				w = x.parent.right
			}

			if w.left.color == BLACK && w.right.color == BLACK {
				// Case 2: Sibling is black with two black children
				w.color = RED
				x = x.parent
			} else {
				if w.right.color == BLACK {
					// Case 3: Sibling is black with red left child, black right child
					w.left.color = BLACK
					w.color = RED
					t.rotateRight(w)
					w = x.parent.right
				}
				// Case 4: Sibling is black with red right child
				w.color = x.parent.color
				x.parent.color = BLACK
				w.right.color = BLACK
				t.rotateLeft(x.parent)
				x = t.root
			}
		} else {
			w := x.parent.left // Sibling (symmetric cases)
			if w.color == RED {
				w.color = BLACK
				x.parent.color = RED
				t.rotateRight(x.parent)
				w = x.parent.left
			}

			if w.right.color == BLACK && w.left.color == BLACK {
				w.color = RED
				x = x.parent
			} else {
				if w.left.color == BLACK {
					w.right.color = BLACK
					w.color = RED
					t.rotateLeft(w)
					w = x.parent.left
				}
				w.color = x.parent.color
				x.parent.color = BLACK
				w.left.color = BLACK
				t.rotateRight(x.parent)
				x = t.root
			}
		}
	}
	x.color = BLACK
}

// rotateLeft performs left rotation around node x
func (t *Tree) rotateLeft(x *Node) {
	y := x.right
	x.right = y.left

	if y.left != t.nil {
		y.left.parent = x
	}

	y.parent = x.parent

	if x.parent == t.nil {
		t.root = y
	} else if x == x.parent.left {
		x.parent.left = y
	} else {
		x.parent.right = y
	}

	y.left = x
	x.parent = y
}

// rotateRight performs right rotation around node x
func (t *Tree) rotateRight(x *Node) {
	y := x.left
	x.left = y.right

	if y.right != t.nil {
		y.right.parent = x
	}

	y.parent = x.parent

	if x.parent == t.nil {
		t.root = y
	} else if x == x.parent.right {
		x.parent.right = y
	} else {
		x.parent.left = y
	}

	y.right = x
	x.parent = y
}

// minimum returns the node with minimum value in subtree rooted at x
func (t *Tree) minimum(x *Node) *Node {
	for x.left != t.nil {
		x = x.left
	}
	return x
}

// maximum returns the node with maximum value in subtree rooted at x
func (t *Tree) maximum(x *Node) *Node {
	for x.right != t.nil {
		x = x.right
	}
	return x
}

// Min returns the minimum value in the tree
func (t *Tree) Min() (int, bool) {
	if t.root == t.nil {
		return 0, false
	}
	return t.minimum(t.root).val, true
}

// Max returns the maximum value in the tree
func (t *Tree) Max() (int, bool) {
	if t.root == t.nil {
		return 0, false
	}
	return t.maximum(t.root).val, true
}

// InOrderTraversal returns values in sorted order
func (t *Tree) InOrderTraversal() []int {
	var result []int
	t.inOrderWalk(t.root, &result)
	return result
}

// inOrderWalk performs in-order traversal
func (t *Tree) inOrderWalk(x *Node, result *[]int) {
	if x != t.nil {
		t.inOrderWalk(x.left, result)
		*result = append(*result, x.val)
		t.inOrderWalk(x.right, result)
	}
}

// String returns a string representation of the tree
func (t *Tree) String() string {
	if t.root == t.nil {
		return "Empty tree"
	}
	return fmt.Sprintf("RBTree with %d nodes: %v", t.size, t.InOrderTraversal())
}

// Validate checks if the tree satisfies red-black tree properties
func (t *Tree) Validate() error {
	if t.root == t.nil {
		return nil
	}

	// Property 1: Root is black
	if t.root.color != BLACK {
		return fmt.Errorf("root is not black")
	}

	// Property 2: No two adjacent red nodes
	// Property 4: All paths from root to leaves have same number of black nodes
	_, err := t.validateNode(t.root)
	return err
}

// validateNode recursively validates red-black properties
func (t *Tree) validateNode(node *Node) (int, error) {
	if node == t.nil {
		return 1, nil // Nil nodes are considered black
	}

	// Check for adjacent red nodes
	if node.color == RED {
		if node.left.color == RED || node.right.color == RED {
			return 0, fmt.Errorf("adjacent red nodes found at %d", node.val)
		}
	}

	// Recursively check subtrees
	leftBlackCount, err := t.validateNode(node.left)
	if err != nil {
		return 0, err
	}

	rightBlackCount, err := t.validateNode(node.right)
	if err != nil {
		return 0, err
	}

	// Check if black counts are equal
	if leftBlackCount != rightBlackCount {
		return 0, fmt.Errorf("unequal black node counts in subtrees of %d", node.val)
	}

	// Add 1 if current node is black
	blackCount := leftBlackCount
	if node.color == BLACK {
		blackCount++
	}

	return blackCount, nil
}
