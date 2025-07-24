## Insertion

- Parent is Black
    - return true

- Parent is Red
    - Parent is right child of grandparent
        - Uncle is red
            - Recolor parent & uncle to black, grandparent to red
            - Move upward and continue
        - Uncle is black
            - Inserted node is left child
                - Right rotation on parent
            - Recolor parent to black, grandparent to red
            - Left Rotation on grandparent to balance the tree
    - Parent is left child of grandparent
        - Uncle is red
            - Recolor parent & uncle to black, grandparent to red
            - Move upward and continue
        - Uncle is black
            - Inserted Node is right child
                - Left rotation on parent
            - Recolor parent to black, grandparent to red
            - Right Rotation on grandparent to balance the tree



## Deletion

- Replacing Node is Red
    - return true

- Replacing Node is Black
    - Replacing Node is right child of parent
        - Sibling is red
            - Recolor sibling to black, parent to red
            - Right rotation on parent

        AND

        - Sibling and its children are black
            - Recolor sibling to red
            - Move up the tree
        - Sibling is black, right child is red, left child is black
            - Recolor right child to black, sibling to red
            - Left rotation on sibling
        - Left Child of sibling is red
            - Recolor sibling to parent color, parent to black, left child to black
            - Right rotation on parent
    - Replacing Node is left child of parent
        - Sibling is red
            - Recolor sibling to black, parent to red
            - Left rotation on parent
        
        AND

        - Sibling and its children are black
            - Recolor sibling to red
            - Move up the tree
        - Sibling is black, left child is red, right child is black
            - Recolor left child to black, sibling to red
            - Right rotation on sibling
        - Right Child of sibling is red
            - Recolor sibling to parent color, parent to black, right child to black
            - Left rotation on parent
    - Recolor replacing node to black