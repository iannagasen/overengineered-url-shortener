package dev.ian.urls.shortener.metrics;

import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

import static org.assertj.core.api.Assertions.assertThat;

class LookupMetricsTest {

   private static final String LOOKUPS_METER_NAME = "shortener.lookups";

   private SimpleMeterRegistry registry;
   private LookupMetrics lookupMetrics;

   @BeforeEach
   void setUp() {
      registry = new SimpleMeterRegistry();
      lookupMetrics = new LookupMetrics( registry );
   }

   @Test
   void testConstructor_givenNewRegistry_thenRegistersBothOutcomesAtZero() {
      assertThat( count( "found" ) ).isEqualTo( 0.0 );
      assertThat( count( "not_found" ) ).isEqualTo( 0.0 );
   }

   @Test
   void testLookupFound_givenOneEvent_thenIncrementsOnlyFound() {
      lookupMetrics.lookupFound( new Events.LookupFound() );

      assertThat( count( "found" ) ).isEqualTo( 1.0 );
      assertThat( count( "not_found" ) ).isEqualTo( 0.0 );
   }

   @Test
   void testLookupNotFound_givenOneEvent_thenIncrementsOnlyNotFound() {
      lookupMetrics.lookupNotFound( new Events.LookupNotFound() );

      assertThat( count( "found" ) ).isEqualTo( 0.0 );
      assertThat( count( "not_found" ) ).isEqualTo( 1.0 );
   }

   private double count( String outcome ) {
      return registry.get( LOOKUPS_METER_NAME ).tag( "outcome", outcome ).counter().count();
   }

}
