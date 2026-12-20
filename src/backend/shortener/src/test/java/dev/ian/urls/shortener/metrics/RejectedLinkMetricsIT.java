package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.IntegrationTest;
import dev.ian.urls.shortener.domain.InvalidUrlReason;
import io.micrometer.core.instrument.MeterRegistry;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;

import java.util.EnumMap;
import java.util.Map;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

// Proves the wiring from HTTP to the counter. Which URL gets which reason is covered in UrlValidatorTest
@IntegrationTest
class RejectedLinkMetricsIT {

   // Literal on purpose: dashboards depend on this name, so a rename must fail the test
   private static final String REJECTED_LINKS_METER_NAME = "shortener.links.rejected";
   private static final String UNSUPPORTED_SCHEME_PROMETHEUS_SERIES =
      "shortener_links_rejected_total{application=\"shortener\",reason=\"unsupported_scheme\"}";

   @Autowired
   private MockMvc mockMvc;

   @Autowired
   private MeterRegistry meterRegistry;

   @ParameterizedTest
   @CsvSource( textBlock = """
      ,                    BLANK
      'ftp://example.com', UNSUPPORTED_SCHEME
      """ )
   void testShorten_givenInvalidUrl_thenIncrementsOnlyItsReason( String url, InvalidUrlReason expected ) throws Exception {
      var before = countPerReason();

      mockMvc.perform( post( "/api/links" )
            .contentType( MediaType.APPLICATION_JSON )
            .content( jsonBody( url ) ) )
         .andExpect( status().isBadRequest() );

      var after = countPerReason();
      for ( var reason : InvalidUrlReason.values() ) {
         double increment = reason == expected ? 1 : 0;
         assertThat( after.get( reason ) ).as( reason.getTagValue() ).isEqualTo( before.get( reason ) + increment );
      }
   }

   @Test
   void testPrometheus_givenAppStarted_thenExposesRejectedCounter() throws Exception {
      String body = mockMvc.perform( get( "/actuator/prometheus" ) )
         .andExpect( status().isOk() )
         .andReturn().getResponse().getContentAsString();

      assertThat( body ).contains( UNSUPPORTED_SCHEME_PROMETHEUS_SERIES );
   }

   private static String jsonBody( String url ) {
      return url == null ? "{\"url\":null}" : "{\"url\":\"" + url + "\"}";
   }

   private Map< InvalidUrlReason, Double > countPerReason() {
      var counts = new EnumMap< InvalidUrlReason, Double >( InvalidUrlReason.class );
      for ( var reason : InvalidUrlReason.values() ) {
         counts.put( reason, meterRegistry.get( REJECTED_LINKS_METER_NAME ).tag( "reason", reason.getTagValue() ).counter().count() );
      }
      return counts;
   }

}
