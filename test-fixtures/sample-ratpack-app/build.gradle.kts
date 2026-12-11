plugins {
    kotlin("jvm") version "2.3.20"
}

repositories {
    mavenCentral()
}

dependencies {
    // Kotlin
    implementation(kotlin("stdlib"))

    // Ratpack dependencies for testing detection
    implementation("io.ratpack:ratpack-core:1.9.0")
    implementation("io.ratpack:ratpack-guice:1.9.0")
    implementation("io.ratpack:ratpack-groovy:1.9.0")

    // Guice for DI testing
    implementation("com.google.inject:guice:5.1.0")
}

// Pin the target JDK so the bytecode (and so the goldens, e.g. javac's lambda
// numbering and member order) doesn't depend on whichever JDK runs Gradle.
kotlin {
    jvmToolchain(21)
}
