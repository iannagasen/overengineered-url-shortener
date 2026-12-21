package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.domain.ShortLink;
import io.micrometer.core.instrument.DistributionSummary;
import io.micrometer.core.instrument.distribution.CountAtBucket;
import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

import java.time.Instant;
import java.util.Arrays;

import static org.assertj.core.api.Assertions.assertThat;

class UrlLengthMetricsTest {

   private static final String URL_LENGTH_METER_NAME = "shortener.url.length";
   private static final String URL_PREFIX = "https://example.com/";

   private SimpleMeterRegistry registry;
   private UrlLengthMetrics urlLengthMetrics;

   @BeforeEach
   void setUp() {
      registry = new SimpleMeterRegistry();
      urlLengthMetrics = new UrlLengthMetrics( registry );
   }

   @Test
   void testConstructor_givenNewRegistry_thenRegistersSummaryWithZeroCount() {
      assertThat( summary().count() ).isZero();
      assertThat( summary().totalAmount() ).isZero();
   }

   // Dashboards and SLO queries use these boundaries, so changing them must fail a test
   @Test
   void testConstructor_givenNewRegistry_thenUsesExpectedBuckets() {
      var buckets = Arrays.stream( summary().takeSnapshot().histogramCounts() ).map( CountAtBucket::bucket );

      assertThat( buckets ).containsExactly( 50.0, 100.0, 200.0, 500.0, 1000.0, 2000.0 );
   }

   @Test
   void testOnLinkPersisted_givenOneEvent_thenRecordsItsLength() {
      urlLengthMetrics.onLinkPersisted( linkPersistedWithUrlLength( 42 ) );

      assertThat( summary().count() ).isEqualTo( 1 );
      assertThat( summary().totalAmount() ).isEqualTo( 42.0 );
   }

   @Test
   void testOnLinkPersisted_givenTwoEvents_thenCountsTwoAndSumsLengths() {
      urlLengthMetrics.onLinkPersisted( linkPersistedWithUrlLength( 30 ) );
      urlLengthMetrics.onLinkPersisted( linkPersistedWithUrlLength( 120 ) );

      assertThat( summary().count() ).isEqualTo( 2 );
      assertThat( summary().totalAmount() ).isEqualTo( 150.0 );
   }

   @Test
   void testOnLinkPersisted_givenLengthOnBoundary_thenCountsInThatBucket() {
      urlLengthMetrics.onLinkPersisted( linkPersistedWithUrlLength( 100 ) );

      assertThat( countAtOrBelow( 50 ) ).isEqualTo( 0.0 );
      assertThat( countAtOrBelow( 100 ) ).isEqualTo( 1.0 );   // le is inclusive
      assertThat( countAtOrBelow( 200 ) ).isEqualTo( 1.0 );   // buckets are cumulative
   }

   @Test
   void testOnLinkPersisted_givenLengthBetweenBuckets_thenCountsFromNextBucketUp() {
      urlLengthMetrics.onLinkPersisted( linkPersistedWithUrlLength( 150 ) );

      assertThat( countAtOrBelow( 100 ) ).isEqualTo( 0.0 );
      assertThat( countAtOrBelow( 200 ) ).isEqualTo( 1.0 );
      assertThat( countAtOrBelow( 2000 ) ).isEqualTo( 1.0 );
   }

   // Above the largest bucket a value only lands in +Inf, which SimpleMeterRegistry does not list
   @Test
   void testOnLinkPersisted_givenLengthAboveLargestBucket_thenCountsOnlyInTotal() {
      urlLengthMetrics.onLinkPersisted( linkPersistedWithUrlLength( 5000 ) );

      assertThat( summary().count() ).isEqualTo( 1 );
      assertThat( summary().takeSnapshot().histogramCounts() ).allSatisfy( bucket -> assertThat( bucket.count() ).isZero() );
   }

   private DistributionSummary summary() {
      return registry.get( URL_LENGTH_METER_NAME ).summary();
   }

   private double countAtOrBelow( double le ) {
      return Arrays.stream( summary().takeSnapshot().histogramCounts() )
         .filter( bucket -> bucket.bucket() == le )
         .findFirst()
         .orElseThrow( () -> new AssertionError( "no bucket le=" + le ) )
         .count();
   }

   private static Events.LinkPersisted linkPersistedWithUrlLength( int length ) {
      String url = URL_PREFIX + "a".repeat( length - URL_PREFIX.length() );
      return new Events.LinkPersisted( new ShortLink( "abc1234", url, Instant.now() ) );
   }

}
