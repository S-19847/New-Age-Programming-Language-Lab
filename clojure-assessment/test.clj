(ns simple.assignment
  (:require [ring.adapter.jetty :refer [run-jetty]]))


(def marks [40 55 70 20 90])


(def passed
  (filter #(>= % 50) marks))

(def bonus
  (map #(+ % 5) marks))

(def total
  (reduce + marks))

(defn save-result []
  (try
    (println "Saving data...")
    (println "Total Marks:" total)
    (catch Exception e
      (println "Error:" (.getMessage e)))))


(defn handler [request]
  {:status 200
   :headers {"Content-Type" "text/plain"}
   :body (str "Passed: "
              passed
              "\nTotal: "
              total)})


(defn -main []
  (println "Original Marks:" marks)
  (println "Passed Students:" passed)
  (println "Bonus Marks:" bonus)
  (println "Total Marks:" total)

  (save-result)

  (run-jetty handler
             {:port 3000
              :join? false}))