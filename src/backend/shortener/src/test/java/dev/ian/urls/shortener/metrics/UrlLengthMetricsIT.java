package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.IntegrationTest;
import io.micrometer.core.instrument.DistributionSummary;
import io.micrometer.core.instrument.MeterRegistry;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.ResultActions;

import java.util.Arrays;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@IntegrationTest
class UrlLengthMetricsIT {

   private static final String URL_LENGTH_METER_NAME = "shortener.url.length";
   private static final String LE_50_PROMETHEUS_SERIES =
      "shortener_url_length_chars_bucket{application=\"shortener\",le=\"50.0\"}";
   private static final String URL = "https://example.com/some/long/path?q=1";   // 38 characters

   @Autowired
   private MockMvc mockMvc;

   @Autowired
   private MeterRegistry meterRegistry;

   @Test
   void testShorten_givenValidUrl_thenRecordsItsLength() throws Exception {
      long countBefore = summary().count();
      double totalBefore = summary().totalAmount();

      shorten( URL ).andExpect( status().isCreated() );

      assertThat( summary().count() ).isEqualTo( countBefore + 1 );
      assertThat( summary().totalAmount() ).isEqualTo( totalBefore + URL.length() );
   }

   @Test
   void testShorten_givenValidUrl_thenCountsInMatchingBucket() throws Exception {
      double le50Before = countAtOrBelow( 50 );

      shorten( URL ).andExpect( status().isCreated() );

      assertThat( countAtOrBelow( 50 ) ).isEqualTo( le50Before + 1 );
   }

   @Test
   void testShorten_givenInvalidUrl_thenRecordsNothing() throws Exception {
      long countBefore = summary().count();

      shorten( "ftp://example.com" ).andExpect( status().isBadRequest() );

      assertThat( summary().count() ).isEqualTo( countBefore );
   }

   @Test
   void testPrometheus_givenAppStarted_thenExposesUrlLengthBuckets() throws Exception {
      String body = mockMvc.perform( get( "/actuator/prometheus" ) )
         .andExpect( status().isOk() )
         .andReturn().getResponse().getContentAsString();

      assertThat( body ).contains( LE_50_PROMETHEUS_SERIES );
   }

   private ResultActions shorten( String url ) throws Exception {
      return mockMvc.perform( post( "/api/links" )
         .contentType( MediaType.APPLICATION_JSON )
         .content( "{\"url\":\"" + url + "\"}" ) );
   }

   // get(...) fails when the meter is missing; summary(name) would quietly create a new one
   private DistributionSummary summary() {
      return meterRegistry.get( URL_LENGTH_METER_NAME ).summary();
   }

   private double countAtOrBelow( double le ) {
      return Arrays.stream( summary().takeSnapshot().histogramCounts() )
         .filter( bucket -> bucket.bucket() == le )
         .findFirst()
         .orElseThrow( () -> new AssertionError( "no bucket le=" + le ) )
         .count();
   }

}
