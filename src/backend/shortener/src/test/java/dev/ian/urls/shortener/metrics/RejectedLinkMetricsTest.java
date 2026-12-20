package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.domain.InvalidUrlReason;
import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.EnumSource;

import static org.assertj.core.api.Assertions.assertThat;

class RejectedLinkMetricsTest {

   private static final String REJECTED_LINKS_METER_NAME = "shortener.links.rejected";

   private SimpleMeterRegistry registry;
   private RejectedLinkMetrics rejectedLinkMetrics;

   @BeforeEach
   void setUp() {
      registry = new SimpleMeterRegistry();
      rejectedLinkMetrics = new RejectedLinkMetrics( registry );
   }

   // EnumSource: a new reason is covered without touching this test
   @ParameterizedTest
   @EnumSource( InvalidUrlReason.class )
   void testConstructor_givenNewRegistry_thenRegistersEveryReasonAtZero( InvalidUrlReason reason ) {
      assertThat( count( reason ) ).isEqualTo( 0.0 );
   }

   @Test
   void testOnUrlRejected_givenOneEvent_thenIncrementsOnlyThatReason() {
      rejectedLinkMetrics.onUrlRejected( new Events.UrlRejected( InvalidUrlReason.MALFORMED ) );

      for ( var reason : InvalidUrlReason.values() ) {
         double expected = reason == InvalidUrlReason.MALFORMED ? 1.0 : 0.0;
         assertThat( count( reason ) ).as( reason.getTagValue() ).isEqualTo( expected );
      }
   }

   private double count( InvalidUrlReason reason ) {
      return registry.get( REJECTED_LINKS_METER_NAME ).tag( "reason", reason.getTagValue() ).counter().count();
   }

}
