plugins {
    `kotlin-dsl`
}

dependencies {
    implementation(libs.kotlin.gradle.plugin)
    implementation("org.jlleitschuh.gradle:ktlint-gradle:${libs.versions.ktlint.gradle.get()}")
    implementation("org.jetbrains.kotlinx:kover-gradle-plugin:${libs.versions.kover.get()}")

    // Workaround so precompiled script plugins can use the version catalog
    // (`libs.*`) without redeclaring versions. See:
    // https://github.com/gradle/gradle/issues/15383
    implementation(files(libs.javaClass.superclass.protectionDomain.codeSource.location))

    constraints {
        // Kover 0.9.11's report generator still depends on freemarker 2.3.32.
        implementation(libs.freemarker) {
            because("GHSA-27j2-h3m2-8237 (template path traversal) is fixed in 2.3.35")
        }
    }
}
