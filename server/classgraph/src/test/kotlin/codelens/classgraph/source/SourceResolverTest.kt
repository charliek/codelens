package codelens.classgraph.source

import codelens.core.model.ClassInfo
import codelens.core.model.ClassName
import codelens.core.model.ClassSource
import codelens.core.model.Visibility
import codelens.core.model.source.SourceLanguage
import codelens.core.model.source.SourceRootInfo
import org.junit.jupiter.api.Test
import org.junit.jupiter.api.io.TempDir
import java.io.File
import kotlin.test.assertEquals
import kotlin.test.assertTrue

class SourceResolverTest {
    @TempDir
    lateinit var tempDir: File

    private fun projectClass(
        fqn: String,
        sourceFile: String?,
    ) = ClassInfo(
        name = ClassName(fqn, fqn.substringAfterLast('.'), fqn.substringBeforeLast('.')),
        source = ClassSource.PROJECT,
        visibility = Visibility.PUBLIC,
        sourceFile = sourceFile,
    )

    private fun write(
        root: File,
        path: String,
        text: String,
    ) = File(root, path).apply {
        parentFile.mkdirs()
        writeText(text)
    }

    private fun resolver(
        vararg classes: ClassInfo,
        roots: List<SourceRootInfo>,
    ) = SourceResolver(roots, classes.associateBy { it.name.fqn })

    @Test
    fun `resolves a Kotlin file facade through its SourceFile`() {
        val kotlinRoot = File(tempDir, "src/main/kotlin")
        write(kotlinRoot, "com/example/Application.kt", "package com.example\n\nfun main() {}\n")
        val roots = listOf(SourceRootInfo(kotlinRoot, "kotlin", "main", ":"))

        val result =
            resolver(projectClass("com.example.ApplicationKt", "Application.kt"), roots = roots)
                .resolveClass("com.example.ApplicationKt")

        val source = result.getOrThrow()
        assertTrue(source.filePath.orEmpty().endsWith("com/example/Application.kt"))
        assertEquals(SourceLanguage.KOTLIN, source.language)
    }

    @Test
    fun `resolves a class declared in a differently named file`() {
        val kotlinRoot = File(tempDir, "src/main/kotlin")
        write(kotlinRoot, "com/example/Models.kt", "package com.example\n\ndata class User(val id: Long)\n")
        val roots = listOf(SourceRootInfo(kotlinRoot, "kotlin", "main", ":"))

        val source =
            resolver(projectClass("com.example.User", "Models.kt"), roots = roots)
                .resolveClass("com.example.User")
                .getOrThrow()

        assertTrue(source.filePath.orEmpty().endsWith("com/example/Models.kt"))
    }

    @Test
    fun `finds a Kotlin file under a java source root`() {
        val javaRoot = File(tempDir, "src/main/java")
        write(javaRoot, "com/example/Util.kt", "package com.example\n\nobject Util\n")
        val roots = listOf(SourceRootInfo(javaRoot, "java", "main", ":"))

        val source =
            resolver(projectClass("com.example.Util", "Util.kt"), roots = roots)
                .resolveClass("com.example.Util")
                .getOrThrow()

        assertEquals(SourceLanguage.KOTLIN, source.language)
    }

    @Test
    fun `falls back to the class-named file when SourceFile is unknown`() {
        val javaRoot = File(tempDir, "src/main/java")
        write(javaRoot, "com/example/Service.java", "package com.example;\n\npublic class Service {}\n")
        val roots = listOf(SourceRootInfo(javaRoot, "java", "main", ":"))

        val source =
            resolver(projectClass("com.example.Service\$Inner", null), roots = roots)
                .resolveClass("com.example.Service\$Inner")
                .getOrThrow()

        assertTrue(source.filePath.orEmpty().endsWith("com/example/Service.java"))
        assertEquals(SourceLanguage.JAVA, source.language)
    }
}
