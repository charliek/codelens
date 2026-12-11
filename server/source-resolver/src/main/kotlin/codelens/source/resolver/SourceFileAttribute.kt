package codelens.source.resolver

import org.objectweb.asm.ClassReader
import org.objectweb.asm.ClassVisitor
import org.objectweb.asm.Opcodes
import org.slf4j.LoggerFactory
import java.io.File
import java.util.zip.ZipFile

/**
 * Reads a class's `SourceFile` attribute (e.g. `EmbeddedServerJvm.kt`) from its
 * binary JAR, so a source JAR can be searched by the file the class was really
 * compiled from rather than one guessed from the class name.
 */
object SourceFileAttribute {
    private val logger = LoggerFactory.getLogger(SourceFileAttribute::class.java)

    /** The `SourceFile` attribute of [className] in [binaryJar], or null if absent or unreadable. */
    fun read(
        binaryJar: File,
        className: String,
    ): String? {
        if (!binaryJar.isFile) return null
        return try {
            ZipFile(binaryJar).use { zip ->
                val entry = zip.getEntry(className.replace('.', '/') + ".class") ?: return null
                val bytes = zip.getInputStream(entry).use { it.readBytes() }
                var sourceFile: String? = null
                ClassReader(bytes).accept(
                    object : ClassVisitor(Opcodes.ASM9) {
                        override fun visitSource(
                            source: String?,
                            debug: String?,
                        ) {
                            sourceFile = source
                        }
                    },
                    ClassReader.SKIP_CODE or ClassReader.SKIP_FRAMES,
                )
                sourceFile
            }
        } catch (e: Exception) {
            // e.g. a class file newer than ASM supports: fall back to name-based lookup.
            logger.debug("Could not read SourceFile attribute of {} in {}: {}", className, binaryJar.name, e.message)
            null
        }
    }
}
