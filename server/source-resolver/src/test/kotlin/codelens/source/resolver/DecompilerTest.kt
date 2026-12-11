package codelens.source.resolver

import org.junit.jupiter.api.Test
import org.junit.jupiter.api.io.TempDir
import java.io.File
import java.util.zip.ZipEntry
import java.util.zip.ZipOutputStream
import kotlin.test.assertContains
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue

class DecompilerTest {
    @TempDir
    lateinit var tempDir: File

    /** Builds a JAR holding the real bytecode of [classes], read from this test's classpath. */
    private fun jarOf(vararg classes: Class<*>): File {
        val jar = File(tempDir, "classes.jar")
        ZipOutputStream(jar.outputStream()).use { zos ->
            for (cls in classes) {
                val path = cls.name.replace('.', '/') + ".class"
                val bytes =
                    checkNotNull(cls.classLoader?.getResourceAsStream(path) ?: ClassLoader.getSystemResourceAsStream(path)) {
                        "bytecode for ${cls.name} not found"
                    }.use { it.readBytes() }
                zos.putNextEntry(ZipEntry(path))
                zos.write(bytes)
                zos.closeEntry()
            }
        }
        return jar
    }

    @Test
    fun `decompile produces source for a class in a JAR`() {
        val jar = jarOf(SourceJarExtractor::class.java, DecompilationException::class.java)

        val source = Decompiler().decompile(jar, SourceJarExtractor::class.java.name).getOrThrow()

        assertContains(source, "class SourceJarExtractor")
        // Anchored filter: a class whose name merely contains the target's is not decompiled too.
        assertFalse(source.contains("class DecompilationException"))
    }

    @Test
    fun `decompile of an inner class returns its outer class`() {
        val jar = jarOf(java.util.AbstractMap::class.java, java.util.AbstractMap.SimpleEntry::class.java)

        val source = Decompiler().decompile(jar, "java.util.AbstractMap\$SimpleEntry").getOrThrow()

        assertContains(source, "class AbstractMap")
        assertContains(source, "SimpleEntry")
    }

    @Test
    fun `decompile fails for a class not in the JAR`() {
        val jar = jarOf(SourceJarExtractor::class.java)

        assertTrue(Decompiler().decompile(jar, "com.example.Missing").isFailure)
    }

    @Test
    fun `SourceFileAttribute reads the file a class was compiled from`() {
        val jar = jarOf(DecompilationException::class.java)

        // DecompilationException is declared in Decompiler.kt, not DecompilationException.kt.
        assertEquals("Decompiler.kt", SourceFileAttribute.read(jar, DecompilationException::class.java.name))
        assertNull(SourceFileAttribute.read(jar, "com.example.Missing"))
        assertNull(SourceFileAttribute.read(File(tempDir, "nope.jar"), "com.example.Missing"))
    }
}
