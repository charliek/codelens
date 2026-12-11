package codelens.source.resolver

import org.slf4j.LoggerFactory
import java.io.File
import java.util.zip.ZipEntry
import java.util.zip.ZipFile

/**
 * Extracts Java/Kotlin source files from source JARs.
 */
class SourceJarExtractor {
    private val logger = LoggerFactory.getLogger(SourceJarExtractor::class.java)

    /**
     * Extracts source code for a specific class from a source JAR.
     *
     * Candidates, in order:
     * 1. `<package dir>/<sourceFileName>` when the bytecode's `SourceFile` attribute is
     *    known. It names the file the class was really compiled from, which for Kotlin
     *    often differs from the class name (`EmbeddedServerJvm.kt` holds the JVM
     *    `actual class EmbeddedServer`; `FooKt` facades come from `Foo.kt`).
     * 2. The conventional path (`com/example/MyClass.java`, then `.kt`), using the
     *    outer class for inner classes.
     *
     * Each candidate is tried at the JAR root, then under a source-set prefix, as Kotlin
     * Multiplatform source JARs lay out files (`jvmMain/io/ktor/...`, `commonMain/...`);
     * a JVM source set wins over a common one. As a last resort — some source JARs drop
     * the package directories (`commonMain/ArgParser.kt` for `kotlinx.cli`) — a file
     * with the candidate's name anywhere is accepted if its `package` line matches.
     *
     * @param sourceJar The source JAR file
     * @param className Fully qualified class name (e.g., "com.example.MyClass")
     * @param sourceFileName The class's `SourceFile` attribute (e.g., "MyClass.kt"), if known
     * @return The source code, or null if not found
     */
    fun extractSource(
        sourceJar: File,
        className: String,
        sourceFileName: String? = null,
    ): String? {
        if (!sourceJar.exists()) {
            logger.warn("Source JAR does not exist: {}", sourceJar.absolutePath)
            return null
        }

        val candidates = candidatePaths(className, sourceFileName)

        return try {
            ZipFile(sourceJar).use { zip ->
                val entry =
                    candidates.firstNotNullOfOrNull { candidate ->
                        zip.getEntry(candidate) ?: findUnderSourceSetPrefix(zip, candidate)
                    } ?: findByFileNameAndPackage(zip, candidates, packageOf(className))

                if (entry == null) {
                    logger.debug("Source not found for {} in {}", className, sourceJar.name)
                    return null
                }

                logger.debug("Found source for {}: {} in {}", className, entry.name, sourceJar.name)
                zip.getInputStream(entry).bufferedReader().use { it.readText() }
            }
        } catch (e: Exception) {
            logger.error("Error extracting source from {}: {}", sourceJar.absolutePath, e.message, e)
            null
        }
    }

    /**
     * The source paths a class may live at, most specific first. Inner classes
     * (`Outer$Inner`) resolve to the outer class's file.
     */
    private fun candidatePaths(
        className: String,
        sourceFileName: String?,
    ): List<String> {
        val outerClass = className.substringBefore('$')
        val packageDir = outerClass.substringBeforeLast('.', "").replace('.', '/')
        val fromSourceFile =
            sourceFileName
                ?.takeIf { it.isNotBlank() && !it.contains('/') && !it.contains('\\') }
                ?.let { if (packageDir.isEmpty()) it else "$packageDir/$it" }
        return listOfNotNull(
            fromSourceFile,
            classToSourcePath(className),
            classToKotlinPath(className),
        ).distinct()
    }

    /**
     * Finds [candidate] nested under a leading directory (e.g. `jvmMain/`), preferring
     * a JVM source set, then the shortest prefix, so `jvmMain/` beats `commonMain/`.
     */
    private fun findUnderSourceSetPrefix(
        zip: ZipFile,
        candidate: String,
    ): ZipEntry? {
        val suffix = "/$candidate"
        return zip
            .entries()
            .asSequence()
            .filter { !it.isDirectory && it.name.endsWith(suffix) }
            .minWithOrNull(
                compareBy<ZipEntry>(
                    { if (it.name.substringBefore('/').contains("jvm", ignoreCase = true)) 0 else 1 },
                    { it.name.length },
                ),
            )
    }

    /**
     * Finds a file named like one of [candidates] at any depth whose `package`
     * declaration is [packageName], for source JARs laid out without package dirs.
     */
    private fun findByFileNameAndPackage(
        zip: ZipFile,
        candidates: List<String>,
        packageName: String,
    ): ZipEntry? {
        val packageLine = Regex("""^\s*package\s+([\w.`]+)""", RegexOption.MULTILINE)
        for (fileName in candidates.map { it.substringAfterLast('/') }.distinct()) {
            val match =
                zip
                    .entries()
                    .asSequence()
                    .filter { !it.isDirectory && (it.name == fileName || it.name.endsWith("/$fileName")) }
                    .sortedWith(
                        compareBy<ZipEntry>(
                            { if (it.name.substringBefore('/').contains("jvm", ignoreCase = true)) 0 else 1 },
                            { it.name.length },
                        ),
                    ).firstOrNull { entry ->
                        val text = zip.getInputStream(entry).bufferedReader().use { it.readText() }
                        val declared =
                            packageLine
                                .find(text)
                                ?.groupValues
                                ?.get(1)
                                ?.replace("`", "") ?: ""
                        declared == packageName
                    }
            if (match != null) return match
        }
        return null
    }

    private fun packageOf(className: String): String = className.substringBefore('$').substringBeforeLast('.', "")

    /**
     * Lists all source files in a source JAR.
     *
     * @param sourceJar The source JAR file
     * @return List of source file paths (e.g., "com/example/MyClass.java")
     */
    fun listSourceFiles(sourceJar: File): List<String> {
        if (!sourceJar.exists()) {
            return emptyList()
        }

        return try {
            ZipFile(sourceJar).use { zip ->
                zip
                    .entries()
                    .asSequence()
                    .filter { !it.isDirectory }
                    .map { it.name }
                    .filter { it.endsWith(".java") || it.endsWith(".kt") }
                    .toList()
            }
        } catch (e: Exception) {
            logger.error("Error listing source files in {}: {}", sourceJar.absolutePath, e.message)
            emptyList()
        }
    }

    /**
     * Extracts all source files from a source JAR to a directory.
     *
     * @param sourceJar The source JAR file
     * @param targetDir The directory to extract to
     * @return Number of files extracted
     */
    fun extractAll(
        sourceJar: File,
        targetDir: File,
    ): Int {
        if (!sourceJar.exists()) {
            return 0
        }

        targetDir.mkdirs()
        val canonicalTargetDir = targetDir.canonicalFile
        var count = 0

        try {
            ZipFile(sourceJar).use { zip ->
                zip
                    .entries()
                    .asSequence()
                    .filter { !it.isDirectory }
                    .filter { it.name.endsWith(".java") || it.name.endsWith(".kt") }
                    .forEach { entry ->
                        // Validate entry path to prevent ZIP slip attacks
                        if (!isValidZipEntry(entry, canonicalTargetDir)) {
                            logger.warn("Skipping potentially malicious ZIP entry: {}", entry.name)
                            return@forEach
                        }

                        val targetFile = File(canonicalTargetDir, entry.name)
                        targetFile.parentFile.mkdirs()
                        zip.getInputStream(entry).use { input ->
                            targetFile.outputStream().use { output ->
                                input.copyTo(output)
                            }
                        }
                        count++
                    }
            }
            logger.info("Extracted {} source files from {} to {}", count, sourceJar.name, targetDir.absolutePath)
        } catch (e: Exception) {
            logger.error("Error extracting source JAR {}: {}", sourceJar.absolutePath, e.message, e)
        }

        return count
    }

    /**
     * Validates that a ZIP entry path does not escape the target directory (ZIP slip prevention).
     */
    private fun isValidZipEntry(
        entry: ZipEntry,
        targetDir: File,
    ): Boolean {
        val targetFile = File(targetDir, entry.name).canonicalFile
        return targetFile.toPath().startsWith(targetDir.toPath())
    }

    /**
     * Converts a fully qualified class name to a Java source file path.
     * Example: "com.example.MyClass" -> "com/example/MyClass.java"
     */
    private fun classToSourcePath(className: String): String {
        // Handle inner classes: com.example.Outer$Inner -> com/example/Outer.java
        val outerClass = className.substringBefore('$')
        return outerClass.replace('.', '/') + ".java"
    }

    /**
     * Converts a fully qualified class name to a Kotlin source file path.
     * Example: "com.example.MyClass" -> "com/example/MyClass.kt"
     */
    private fun classToKotlinPath(className: String): String {
        val outerClass = className.substringBefore('$')
        return outerClass.replace('.', '/') + ".kt"
    }
}
