(ns assignment.core)

(defn safe-divide [a b]
  (try
    (/ a b)
    (catch ArithmeticException e
      "Cannot divide by zero")
    (finally
      (println "Division attempted"))))

(defn check-age [age]
  (if (neg? age)
    (throw (ex-info "Invalid age"
                    {:age age}))
    "Valid age"))

(println (safe-divide 10 2))
(println (safe-divide 5 0))

(println (check-age 25))

(try
  (check-age -5)
  (catch Exception e
    (println (ex-message e))
    (println (ex-data e))))