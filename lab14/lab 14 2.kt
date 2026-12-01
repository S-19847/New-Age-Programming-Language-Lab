fun main() {
    println("--- Nullable and Non-Nullable Types ---")
    val nonNullable: String = "Hello Kotlin"
    var nullable: String? = "Kotlin Programming"
    println("Non-Nullable String: $nonNullable")
    println("Nullable String: $nullable")

    // The following line causes a compile-time error:
    // val invalid: String = null

    nullable = null
    println("Nullable String after assigning null: $nullable")

    println("\n--- Safe Call Operator ---")
    val message: String? = "Kotlin"
    val emptyMessage: String? = null
    println("Length of Message: ${message?.length}")
    println("Length of Null Message: ${emptyMessage?.length}")

    println("\n--- Elvis Operator ---")
    val username: String? = null
    val displayName = username ?: "Guest"
    println("Username: $username")
    println("Display Name: $displayName")

    println("\n--- Not-Null Assertion Operator ---")
    val nullValue: String? = null
    try {
        println("Length: ${nullValue!!.length}")
    } catch (e: NullPointerException) {
        println("NullPointerException caught successfully!")
        println("Cannot force-unwrap a null value.")
    }

    println("\nProgram completed successfully.")
}