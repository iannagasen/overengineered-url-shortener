package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.domain.ShortLink;
import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

import java.time.Instant;

import static org.assertj.core.api.Assertions.assertThat;

class PersistedLinkMetricsTest {

   private static final String PERSISTED_LINKS_COUNTER = "shortener.links.persisted";

   private SimpleMeterRegistry registry;
   private PersistedLinkMetrics persistedLinkMetrics;

   @BeforeEach
   void setUp() {
      registry = new SimpleMeterRegistry();
      persistedLinkMetrics = new PersistedLinkMetrics( registry );
   }

   @Test
   void testConstructor_givenNewRegistry_thenRegistersCounterAtZero() {
      assertThat( registry.get( PERSISTED_LINKS_COUNTER ).counter().count() )
         .isEqualTo( 0.0 );
   }

   @Test
   void testOnLinkPersisted_givenTwoEvents_thenCountsTwo() {
      persistedLinkMetrics.onLinkPersisted( new Events.LinkPersisted( new ShortLink( "abcdefg", "http://facebook.com", Instant.now() ) ) );
      persistedLinkMetrics.onLinkPersisted( new Events.LinkPersisted( new ShortLink( "abcdefh", "http://facebook.com", Instant.now() ) ) );

      assertThat( registry.get( PERSISTED_LINKS_COUNTER ).counter().count() )
         .isEqualTo( 2.0 );
   }

}
