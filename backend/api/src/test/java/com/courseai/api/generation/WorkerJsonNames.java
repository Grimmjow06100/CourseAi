package com.courseai.api.generation;

import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.HashSet;
import java.util.Set;
import java.util.TreeSet;
import java.util.regex.Pattern;

import tools.jackson.databind.JsonNode;

import static org.assertj.core.api.Assertions.assertThat;

/**
 * Compares the keys the API reads and writes with the json tags of the worker. Go ignores case when it reads JSON,
 * so a difference such as {@code questionID} would otherwise go unnoticed. Needs the full repository.
 */
final class WorkerJsonNames {

    private static final Path WORKER = Path.of("..", "workers", "internal");
    private static final Pattern TAG = Pattern.compile("json:\"(\\w+)");
    private static final Set<String> DECLARED = declared();

    private WorkerJsonNames() {}

    static void assertDeclaredByTheWorker(JsonNode document) {
        var unknown = new TreeSet<String>();
        collect(document, unknown);
        unknown.removeAll(DECLARED);
        assertThat(unknown).as("JSON keys without a matching json tag in the worker").isEmpty();
    }

    private static void collect(JsonNode node, Set<String> names) {
        names.addAll(node.propertyNames());
        node.forEach(child -> collect(child, names));
    }

    private static Set<String> declared() {
        var names = new HashSet<String>();
        for (var directory : new String[] {"domain", "contract"}) {
            try (var files = Files.walk(WORKER.resolve(directory))) {
                for (var file : files.filter(f -> f.toString().endsWith(".go") && !f.toString().endsWith("_test.go"))
                        .toList()) {
                    TAG.matcher(Files.readString(file)).results().forEach(match -> names.add(match.group(1)));
                }
            } catch (IOException e) {
                throw new UncheckedIOException(e);
            }
        }
        return names;
    }
}
