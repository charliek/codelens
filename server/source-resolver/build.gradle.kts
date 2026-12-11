plugins {
    id("codelens.kotlin-module")
}

dependencies {
    implementation(project(":server:core"))
    implementation(libs.logback.classic)

    // CFR decompiler for bytecode-to-source conversion.
    implementation(libs.cfr.decompiler)

    // Reads a class's SourceFile attribute to locate it in a source JAR.
    implementation(libs.asm)

    // HTTP client for Maven Central downloads.
    implementation(libs.okhttp)

    testImplementation(libs.okhttp.mockwebserver)
}
