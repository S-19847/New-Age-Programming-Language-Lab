;; Java Interoperability in Clojure

(println "--- Java Interoperability in Clojure ---")

;; 1. Calling Java Static Methods
(println "\n1. Java Static Methods")
(println "Absolute Value of -25:" (Math/abs (int -25)))
(println "Current Time in Milliseconds:" (System/currentTimeMillis))

;; 2. Creating Java Object Instances
(println "\n2. Java Object Creation")
(def java-list (new java.util.ArrayList))
(.add java-list "Apple")
(.add java-list "Banana")
(.add java-list "Mango")
(println "Java ArrayList:" java-list)

(def java-map (new java.util.HashMap))
(.put java-map "Name" "Arya")
(.put java-map "Age" 21)
(.put java-map "City" "Delhi")
(println "Java HashMap:" java-map)

;; 3. Invoking Instance Methods
(println "\n3. Java Instance Methods")
(println "ArrayList Size:" (.size java-list))
(println "First Element:" (.get java-list 0))
(println "HashMap Name:" (.get java-map "Name"))

(.remove java-list "Banana")
(println "ArrayList after removal:" java-list)

;; 4. Converting Between Clojure and Java Collections
(println "\n4. Collection Conversion")

;; Clojure Vector to Java ArrayList
(def clojure-vector [10 20 30 40])
(def converted-list (java.util.ArrayList. clojure-vector))
(println "Clojure Vector:" clojure-vector)
(println "Java ArrayList:" converted-list)

;; Java ArrayList to Clojure Vector
(def converted-vector (vec converted-list))
(println "Converted Clojure Vector:" converted-vector)

;; Java HashMap to Clojure Map
(def converted-map (into {} java-map))
(println "Converted Clojure Map:" converted-map)

(println "\nJava interoperability demonstrated successfully.")
```[cite: 26, 27, 28]