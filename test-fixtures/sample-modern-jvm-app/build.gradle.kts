// A self-contained Java 25 + Kotlin fixture: the current LTS's language
// features (records, sealed types, pattern switches, flexible constructor
// bodies, module imports, scoped values, virtual threads) compiled to class-file
// version 69, alongside Kotlin file facades and multi-class files. No
// third-party dependencies, so it builds offline and the goldens stay stable.
plugins {
    java
    kotlin("jvm") version "2.5.0"
}

repositories {
    mavenCentral()
}

kotlin {
    jvmToolchain(25)
}

dependencies {
    implementation(kotlin("stdlib"))
}
