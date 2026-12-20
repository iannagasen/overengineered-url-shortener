package dev.ian.urls.shortener.api;

import dev.ian.urls.shortener.IntegrationTest;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.test.web.servlet.MockMvc;

import static org.hamcrest.Matchers.containsString;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@IntegrationTest
class ActuatorIT {

   @Autowired
   private MockMvc mockMvc;

   @Test
   void testPrometheus_givenServedRequest_thenExposesJvmHttpAndDbMetrics() throws Exception {
      // Serve one request first, so HTTP server metrics exist
      mockMvc.perform( get( "/doesNotExist" ) ).andExpect( status().isNotFound() );

      mockMvc.perform( get( "/actuator/prometheus" ) )
         .andExpect( status().isOk() )
         .andExpect( content().string( containsString( "jvm_memory_used_bytes" ) ) )
         .andExpect( content().string( containsString( "http_server_requests_seconds_bucket" ) ) )
         .andExpect( content().string( containsString( "hikaricp_connections_active" ) ) )
         .andExpect( content().string( containsString( "application=\"shortener\"" ) ) );
   }
}
