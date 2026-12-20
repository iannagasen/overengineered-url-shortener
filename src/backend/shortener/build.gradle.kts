plugins {
    java
    alias(libs.plugins.spring.boot)
    alias(libs.plugins.spring.dep.management)
}

group = "dev.ian.urls"
version = "0.0.1-SNAPSHOT"

java {
    toolchain {
        languageVersion = JavaLanguageVersion.of(26)
    }
}

repositories {
    mavenCentral()
}

dependencies {
    implementation(libs.spring.starter.actuator)
    implementation(libs.spring.starter.webmvc)
    implementation(libs.bundles.persistence)
    runtimeOnly(libs.postgresql)
    runtimeOnly(libs.micrometer.prometheus)
    // @Observed only works if AspectJ is on the classpath. data-jpa already pulls in
    // aspectjweaver by accident, but declaring it here means removing JPA can't silently
    // turn off the observability annotations.
    implementation(libs.spring.starter.aspectj)
    compileOnly(libs.lombok)
    annotationProcessor(libs.lombok)

    testImplementation(libs.bundles.spring.test)
    testImplementation(libs.bundles.testcontainers)
    testCompileOnly(libs.lombok)
    testAnnotationProcessor(libs.lombok)
    testRuntimeOnly(libs.junit.launcher)
}

tasks.withType<Test> {
    useJUnitPlatform()
}

// Unit tests only: *IT classes need Docker (Testcontainers) and run in integrationTest
tasks.test {
    exclude("**/*IT.class")
}

val integrationTest by tasks.registering(Test::class) {
    description = "Runs integration tests (*IT) against Testcontainers."
    group = LifecycleBasePlugin.VERIFICATION_GROUP
    testClassesDirs = sourceSets.test.get().output.classesDirs
    classpath = sourceSets.test.get().runtimeClasspath
    include("**/*IT.class")
    shouldRunAfter(tasks.test)
}

tasks.check {
    dependsOn(integrationTest)
}

// Fixed name so the Dockerfile doesn't depend on the version
tasks.bootJar {
    archiveFileName = "app.jar"
}
