;; Exception Handling and Error Management in Clojure

(println "--- Exception Handling in Clojure ---")

;; 1. ArithmeticException
(println "\n1. Handling ArithmeticException")
(try
  (let [result (/ 100 0)]
    (println "Result:" result))
  (catch ArithmeticException e
    (println "Arithmetic Error:" (ex-message e))
    (println "Recovery: Division by zero is not allowed."))
  (finally
    (println "Arithmetic operation completed.")))

;; 2. NullPointerException
(println "\n2. Handling NullPointerException")
(try
  (let [text nil]
    (.length ^String text))
  (catch NullPointerException e
    (println "Null Pointer Error:" (ex-message e))
    (println "Recovery: Null value detected. Using default value.")
    (println "Default String Length:" (.length "Default")))
  (finally
    (println "Null check completed.")))

;; 3. Custom Exception using ex-info
(defn validate-age [age]
  (if (< age 18)
    (throw
     (ex-info
      "Age must be 18 or above."
      {:type :invalid-age
       :provided-age age}))
    (str "Age " age " is valid.")))

(println "\n3. Handling Custom Exception")
(try
  (println (validate-age 15))
  (catch clojure.lang.ExceptionInfo e
    (println "Custom Error:" (ex-message e))
    (println "Error Details:" (ex-data e))
    (println "Recovery: Please enter an age of 18 or above."))
  (finally
    (println "Age validation completed.")))

;; 4. Successful Execution
(println "\n4. Successful Execution")
(try
  (println "10 / 2 =" (/ 10 2))
  (catch Exception e
    (println "Unexpected Error:" (ex-message e)))
  (finally
    (println "Successful operation completed.")))

(println "\nAll exception handling demonstrations completed.")
```[cite: 30, 31, 32, 33]