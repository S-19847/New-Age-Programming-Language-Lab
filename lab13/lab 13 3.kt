import java.util.Scanner
import kotlin.math.abs

fun digitAverageFromInput() {
    val scanner = Scanner(System.`in`)
    print("Enter an integer: ")
    val number = scanner.nextInt()

    val digits = abs(number).toString().map { it.digitToInt() }
    val average = if (digits.isNotEmpty()) digits.average() else 0.0

    println("Digits: ${digits.joinToString(", ")}")
    println("Average of digits: $average")
}