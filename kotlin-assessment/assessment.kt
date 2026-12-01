data class Product(
    val name: String,
    val price: Double?,
    val category: String
)

// Extension Function 1: Null-safe display info for a Product
fun Product.showInfo(): String {
    return "$name - ₹${price ?: 0.0}"
}

// Extension Function 2: Total price across a list of Products
fun List<Product>.totalPrice(): Double {
    return this.map { it.price ?: 0.0 }.sum()
}

// Extension Function 3: Format a readable report for any product list
fun List<Product>.formatReport(): String {
    if (this.isEmpty()) return "No products available."
    return joinToString(separator = "\n") { "  • ${it.showInfo()} [${it.category}]" }
}

class Catalog {
    val products = mutableListOf<Product>()

    fun product(
        name: String,
        price: Double?,
        category: String
    ) {
        products.add(Product(name, price, category))
    }
}

// DSL builder for configuring a Catalog
fun catalog(block: Catalog.() -> Unit): Catalog {
    val c = Catalog()
    c.block()
    return c
}

// Report DSL builder
class CatalogReport {
    private val lines = mutableListOf<String>()

    fun section(title: String, body: () -> String) {
        lines.add("=== $title ===")
        lines.add(body())
    }

    fun build(): String = lines.joinToString("\n\n")
}

fun report(block: CatalogReport.() -> Unit): String {
    val r = CatalogReport()
    r.block()
    return r.build()
}

fun main() {
    val store = catalog {
        product("Laptop", 55000.0, "Electronics")
        product("Mouse", 800.0, "Electronics")
        product("Notebook", 50.0, "Stationery")
        product("Pen", null, "Stationery")
    }

    val items = store.products

    // 1. map: Transform products into formatted labels
    val labels = items.map { "${it.name} (₹${it.price ?: 0.0})" }

    // 2. filter: Keep only priced items above ₹100
    val expensiveItems = items.filter { (it.price ?: 0.0) > 100.0 }

    // 3. reduce: Compute total cost using reduce
    val totalViaReduce = items
        .map { it.price ?: 0.0 }
        .reduce { acc, current -> acc + current }

    // 4. groupBy: Group products by category
    val groupedByCategory = items.groupBy { it.category }

    // Generate output using the report DSL
    val output = report {
        section("All Products") {
            items.formatReport()
        }
        section("Map (Labels)") {
            labels.joinToString(", ")
        }
        section("Filter (Price > ₹100)") {
            expensiveItems.formatReport()
        }
        section("Reduce & Extension Total") {
            "Total via reduce: ₹$totalViaReduce | Total via extension: ₹${items.totalPrice()}"
        }
        section("GroupBy Category") {
            groupedByCategory.entries.joinToString("\n") { (category, groupList) ->
                "$category (${groupList.size} items, subtotal ₹${groupList.totalPrice()}):\n${groupList.formatReport()}"
            }
        }
    }

    println(output)
}