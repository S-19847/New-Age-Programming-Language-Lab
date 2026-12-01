;; Clojure Core Immutable Data Structures
;; 1. LIST
(println "--- LIST OPERATIONS ---")
(def my-list '(10 20 30 40))
(println "Original List:" my-list)
(println "First Element:" (first my-list))
(println "Rest of List:" (rest my-list))

(def new-list (conj my-list 5))
(println "New List after conj:" new-list)
(println "Original List remains:" my-list)

;; 2. VECTOR
(println "\n--- VECTOR OPERATIONS ---")
(def my-vector [10 20 30 40])
(println "Original Vector:" my-vector)
(println "Element at index 2:" (get my-vector 2))
(println "Vector Count:" (count my-vector))

(def new-vector (conj my-vector 50))
(println "New Vector after conj:" new-vector)
(println "Original Vector remains:" my-vector)

;; 3. MAP
(println "\n--- MAP OPERATIONS ---")
(def my-map {:name "Arya" :age 21 :marks 85})
(println "Original Map:" my-map)
(println "Name:" (get my-map :name))

(def updated-map (assoc my-map :city "Delhi"))
(println "New Map after assoc:" updated-map)

(def removed-map (dissoc my-map :age))
(println "New Map after dissoc:" removed-map)
(println "Original Map remains:" my-map)

;; 4. SET
(println "\n--- SET OPERATIONS ---")
(def my-set #{10 20 30 40})
(println "Original Set:" my-set)
(println "Contains 20:" (contains? my-set 20))

(def added-set (conj my-set 50))
(println "New Set after conj:" added-set)

(def removed-set (disj my-set 30))
(println "New Set after disj:" removed-set)
(println "Original Set remains:" my-set)

(println "\nAll immutable data structure operations completed.")
```[cite: 18, 19, 20]