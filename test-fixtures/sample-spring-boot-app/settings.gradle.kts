plugins {
    // This fixture is a Java 21 target (jvmToolchain(21)) while codelens itself
    // builds on JDK 25: provision a JDK 21 when Gradle can't detect one locally.
    id("org.gradle.toolchains.foojay-resolver-convention") version "1.0.0"
}

rootProject.name = "sample-spring-boot-app"
