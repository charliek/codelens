plugins {
    id("codelens.kotlin-module")
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.shadow)
    application
}

application {
    mainClass.set("codelens.server.ApplicationKt")
    // The Gradle Tooling API loads its native-platform library in-process;
    // since JDK 24 that prints a restricted-method warning unless allowed.
    applicationDefaultJvmArgs = listOf("--enable-native-access=ALL-UNNAMED")
}

dependencies {
    implementation(project(":server:core"))
    implementation(project(":server:classgraph"))
    implementation(project(":server:ktlint"))
    implementation(project(":server:gradle-resolver"))
    implementation(project(":server:source-resolver"))

    implementation(libs.ktor.server.core)
    implementation(libs.ktor.server.netty)
    implementation(libs.ktor.server.content.negotiation)
    implementation(libs.ktor.serialization.json)
    implementation(libs.ktor.server.status.pages)

    implementation(libs.kotlinx.cli)
    implementation(libs.logback.classic)

    testImplementation(libs.ktor.server.test.host)
    testImplementation(libs.ktor.client.content.negotiation)
}

tasks.shadowJar {
    archiveFileName = "codelens-server-all.jar"
    // Same as applicationDefaultJvmArgs above, for `java -jar` (JDK 22+ reads
    // this manifest attribute for executable JARs).
    manifest {
        attributes("Enable-Native-Access" to "ALL-UNNAMED")
    }
    mergeServiceFiles()
    // Shadow drops duplicates (EXCLUDE) before transformers run, so a merging
    // transformer only sees the first copy of a file unless its paths opt in:
    // service files (ktlint rule sets, SLF4J, ktor config loaders) and the
    // `.kotlin_module` files kotlin-compiler-embeddable (via ktlint) and
    // kotlin-reflect both ship. Everything else keeps EXCLUDE.
    // https://gradleup.com/shadow/configuration/merging/#handling-duplicates-strategy
    filesMatching(listOf("META-INF/services/**", "META-INF/*.kotlin_module")) {
        duplicatesStrategy = DuplicatesStrategy.INCLUDE
    }
    // Guard the merge: the finished JAR must not hold two entries at one path.
    failOnDuplicateEntries = true
}
