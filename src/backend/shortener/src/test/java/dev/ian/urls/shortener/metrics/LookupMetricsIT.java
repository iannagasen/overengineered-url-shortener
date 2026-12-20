package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.IntegrationTest;
import dev.ian.urls.shortener.domain.ShortLink;
import dev.ian.urls.shortener.service.ShortenerService;
import io.micrometer.core.instrument.MeterRegistry;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.test.web.servlet.MockMvc;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@IntegrationTest
public class LookupMetricsIT {

   @Autowired
   MockMvc mockMvc;

   @Autowired
   ShortenerService shortenerService;

   @Autowired
   MeterRegistry meterRegistry;

   private static final String URL = "https://example.com/some/long/path?q=1";
   private static final String LOOKUPS_METER_NAME = "shortener.lookups";
   private static final String FOUND_OPEN_METRICS_LINE = "shortener_lookups_total{application=\"shortener\",outcome=\"found\"}";
   private static final String NOT_FOUND_OPEN_METRICS_LINE = "shortener_lookups_total{application=\"shortener\",outcome=\"not_found\"}";
   private String code;

   @BeforeEach
   void setup() {
      ShortLink shortLink = shortenerService.shorten( URL );
      this.code = shortLink.code();
   }

   @Test
   void testResolve_givenKnownCode_thenIncrementFoundLookupsByOne() throws Exception {
      double found = getFoundLookupCount();
      double notFound = getNotFoundLookupCount();

      mockMvc.perform( get( "/" + this.code ) ).andExpect( status().is3xxRedirection() );

      assertThat( getFoundLookupCount() ).isEqualTo( found + 1 );
      assertThat( getNotFoundLookupCount() ).isEqualTo( notFound );
   }

   @Test
   void testResolve_givenUnknownCode_thenIncrementNotFoundLookupsByOne() throws Exception {
      double found = getFoundLookupCount();
      double notFound = getNotFoundLookupCount();

      mockMvc.perform( get( "/UNKNOWN" ) ).andExpect( status().isNotFound() );

      assertThat( getFoundLookupCount() ).isEqualTo( found );
      assertThat( getNotFoundLookupCount() ).isEqualTo( notFound + 1 );
   }

   @Test
   void testPrometheus_givenAppStarted_thenExposesLookupsCounter() throws Exception {
      String body = mockMvc.perform( get( "/actuator/prometheus" ) )
         .andExpect( status().isOk() )
         .andReturn().getResponse().getContentAsString();

      assertThat( body )
         .contains( FOUND_OPEN_METRICS_LINE )
         .contains( NOT_FOUND_OPEN_METRICS_LINE );
   }

   private double getFoundLookupCount() {
      return meterRegistry.get( LOOKUPS_METER_NAME ).tag( "outcome", "found" ).counter().count();
   }

   private double getNotFoundLookupCount() {
      return meterRegistry.get( LOOKUPS_METER_NAME ).tag( "outcome", "not_found" ).counter().count();
   }
}
