;; Sequence Transformations in Clojure

;; First Collection
(def numbers1 [1 2 3 4 5 6])

;; Second Collection
(def numbers2 [10 15 20 25 30 35])

;; 1. MAP Square each element
(println "--- MAP: SQUARE NUMBERS ---")
(println "Original List 1:" numbers1)
(println "Squared List 1:" (map #(* % %) numbers1))

(println "\nOriginal List 2:" numbers2)
(println "Squared List 2:" (map #(* % %) numbers2))

;; 2. FILTER Select even numbers
(println "\n--- FILTER: EVEN NUMBERS ---")
(println "Original List 1:" numbers1)
(println "Even Numbers 1:" (filter even? numbers1))

(println "\nOriginal List 2:" numbers2)
(println "Even Numbers 2:" (filter even? numbers2))

;; 3. REDUCE Calculate sum
(println "\n--- REDUCE: SUM OF ELEMENTS ---")
(println "Original List 1:" numbers1)
(println "Sum of List 1:" (reduce + numbers1))

(println "\nOriginal List 2:" numbers2)
(println "Sum of List 2:" (reduce + numbers2))

;; 4. TAKE AND DROP
(println "\n--- TAKE AND DROP OPERATIONS ---")
(println "Original List 1:" numbers1)
(println "First 3 Elements:" (take 3 numbers1))
(println "After Dropping 3 Elements:" (drop 3 numbers1))

(println "\nOriginal List 2:" numbers2)
(println "First 3 Elements:" (take 3 numbers2))
(println "After Dropping 3 Elements:" (drop 3 numbers2))

;; 5. THREADING MACRO (->>)
(println "\n--- THREADING MACRO DEMONSTRATION ---")
(def result1
  (->> numbers1
       (filter even?)
       (map #(* % %))
       (reduce +)))

(def result2
  (->> numbers2
       (filter even?)
       (map #(* % %))
       (reduce +)))

(println "Collection 1: Filter even, square, and sum =" result1)
(println "Collection 2: Filter even, square, and sum =" result2)

(println "\nAll sequence transformations completed successfully.")
```[cite: 22, 23, 24]