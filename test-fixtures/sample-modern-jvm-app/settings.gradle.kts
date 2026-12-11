plugins {
    // A Java 25 target (jvmToolchain(25)); provision the JDK when Gradle can't
    // detect one locally.
    id("org.gradle.toolchains.foojay-resolver-convention") version "1.0.0"
}

rootProject.name = "sample-modern-jvm-app"
