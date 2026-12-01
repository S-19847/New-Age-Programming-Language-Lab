fun calculateBonus(salary: Double, deptCode: String, yearsOfExperience: Int): Double {
    val bonusRate = when (deptCode.uppercase()) {
        "IT" -> if (yearsOfExperience > 5) 0.20 else 0.10
        "HR" -> if (yearsOfExperience > 3) 0.15 else 0.08
        "FINANCE" -> if (yearsOfExperience >= 4) 0.18 else 0.10
        else -> 0.10
    }
    return salary * bonusRate
}