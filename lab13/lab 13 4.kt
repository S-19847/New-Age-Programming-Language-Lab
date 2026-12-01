import java.util.Scanner
import kotlin.math.abs

fun main() {
    // Task 1
    println("Hello Kotlin!!!")

    // Task 2
    val salary = 60000.0
    val deptCode = "IT"
    val yearsOfExperience = 6

    val bonusRate = when (deptCode.uppercase()) {
        "IT" -> if (yearsOfExperience > 5) 0.20 else 0.10
        "HR" -> if (yearsOfExperience > 3) 0.15 else 0.08
        "FINANCE" -> if (yearsOfExperience >= 4) 0.18 else 0.10
        else -> 0.10
    }
    val bonusAmount = salary * bonusRate
    println("Bonus for $deptCode ($yearsOfExperience yrs) on salary $salary: $bonusAmount")

    // Task 3
    val scanner = Scanner(System.`in`)
    print("Enter an integer: ")
    if (scanner.hasNextInt()) {
        val number = scanner.nextInt()
        val digits = abs(number).toString().map { it.digitToInt() }
        val average = digits.average()
        println("Average of individual digits of $number: $average")
    } else {
        println("Please enter a valid integer.")
    }
}