package dev.ian.urls.shortener;

import org.springframework.boot.micrometer.metrics.test.autoconfigure.AutoConfigureMetrics;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.context.annotation.Import;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;

/**
 * The single shared configuration for all integration tests: every IT uses only this, so they share one
 * Spring context and one Postgres container. Mocks, properties or profiles on one class start a new context.
 */
@Target( ElementType.TYPE )
@Retention( RetentionPolicy.RUNTIME )
@SpringBootTest
@AutoConfigureMockMvc
@AutoConfigureMetrics   // tests disable metrics export by default; this turns it on
@Import( TestcontainersConfiguration.class )
public @interface IntegrationTest {
}
