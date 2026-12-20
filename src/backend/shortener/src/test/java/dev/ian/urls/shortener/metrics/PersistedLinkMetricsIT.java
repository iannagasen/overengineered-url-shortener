package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.IntegrationTest;
import io.micrometer.core.instrument.MeterRegistry;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@IntegrationTest
class PersistedLinkMetricsIT {

   // Literal on purpose: dashboards depend on this name, so a rename must fail the test
   private static final String PERSISTED_LINKS_COUNTER = "shortener.links.persisted";
   private static final String URL = "https://example.com/some/long/path?q=1";
   private static final String OPEN_METRICS_STRING = "shortener_links_persisted_total{application=\"shortener\"}";

   @Autowired
   private MockMvc mockMvc;

   @Autowired
   private MeterRegistry meterRegistry;

   @Test
   void testShorten_givenValidUrl_thenIncrementsPersistedCounterByOne() throws Exception {
      double before = getCount();

      mockMvc.perform( post( "/api/links" )
            .contentType( MediaType.APPLICATION_JSON )
            .content( "{\"url\":\"" + URL + "\"}" ) )
         .andExpect( status().isCreated() );

      assertThat( getCount() ).isEqualTo( before + 1 );
   }

   @Test
   void testShorten_givenInvalidUrl_thenDoesNotIncrementPersistedCounter() throws Exception {
      double before = getCount();

      mockMvc.perform( post( "/api/links" )
            .contentType( MediaType.APPLICATION_JSON )
            .content( "{\"url\":\"ftp://example.com\"}" ) )
         .andExpect( status().isBadRequest() );

      assertThat( getCount() ).isEqualTo( before );
   }

   @Test
   void testPrometheus_givenAppStarted_thenExposesPersistedCounter() throws Exception {
      String body = mockMvc.perform( get( "/actuator/prometheus" ) )
         .andExpect( status().isOk() )
         .andReturn().getResponse().getContentAsString();

      assertThat( body ).contains( OPEN_METRICS_STRING );
   }

   private double getCount() {
      return meterRegistry.get( PERSISTED_LINKS_COUNTER ).counter().count();
   }

}
