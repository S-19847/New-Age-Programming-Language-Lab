data class Student(val name: String, val percentage: Double)

fun main() {
    println("--- Read-Only Collections ---")
    val list = listOf(10, 20, 30, 40)
    val set = setOf(10, 20, 30)
    val map = mapOf(1 to "Java", 2 to "Kotlin")

    println("List: $list")
    println("List Get: ${list[1]}")
    println("List Contains 30: ${list.contains(30)}")
    println("Set: $set")
    println("Set Contains 20: ${set.contains(20)}")
    println("Map: $map")
    println("Map Get: ${map[2]}")

    println("\n--- Mutable Collections ---")
    val mutableList = mutableListOf(10, 20, 30)
    mutableList.add(40)
    mutableList.remove(20)
    println("Mutable List: $mutableList")

    val mutableSet = mutableSetOf(10, 20, 30)
    mutableSet.add(40)
    mutableSet.remove(10)
    println("Mutable Set: $mutableSet")

    val mutableMap = mutableMapOf(1 to "Java", 2 to "Kotlin")
    mutableMap[3] = "Python"
    mutableMap.remove(1)
    println("Mutable Map: $mutableMap")

    println("\n--- Functional Transformations ---")
    val numbers = listOf(1, 2, 3, 4, 5)
    println("Original List: $numbers")

    val squared = numbers.map { it * it }
    println("Map (Squares): $squared")

    val even = numbers.filter { it % 2 == 0 }
    println("Filter (Even Numbers): $even")

    val sum = numbers.reduce { acc, num -> acc + num }
    println("Reduce (Sum): $sum")

    println("\n--- Sorting and Grouping ---")
    val students = listOf(
        Student("Rahul", 85.0),
        Student("Rohan", 92.0),
        Student("Aman", 76.0),
        Student("Karan", 88.0)
    )

    val sorted = students.sortedByDescending { it.percentage }
    println("Students Sorted by Percentage:")
    sorted.forEach {
        println("${it.name}: ${it.percentage}%")
    }

    val grouped = students.groupBy {
        if (it.percentage >= 80) "Above or Equal to 80" else "Below 80"
    }

    println("\nGrouped Students:")
    grouped.forEach { (group, members) ->
        println("$group: ${members.map { it.name }}")
    }
}