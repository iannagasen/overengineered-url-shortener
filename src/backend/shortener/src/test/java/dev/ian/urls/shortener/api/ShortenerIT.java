package dev.ian.urls.shortener.api;

import dev.ian.urls.shortener.TestcontainersConfiguration;
import dev.ian.urls.shortener.persistence.ShortLinkRepository;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@SpringBootTest
@AutoConfigureMockMvc
@Import( TestcontainersConfiguration.class )
class ShortenerIT {

   private static final String URL = "https://example.com/some/long/path?q=1";

   @Autowired
   private MockMvc mockMvc;

   @Autowired
   private ShortLinkRepository repository;

   @Test
   void testShortenThenRedirect_givenValidUrl_thenRedirectsToOriginalUrl() throws Exception {
      String body = mockMvc.perform( post( "/api/links" )
            .contentType( MediaType.APPLICATION_JSON )
            .content( "{\"url\":\"" + URL + "\"}" ) )
         .andExpect( status().isCreated() )
         .andExpect( jsonPath( "$.code" ).isString() )
         .andExpect( jsonPath( "$.originalUrl" ).value( URL ) )
         .andExpect( jsonPath( "$.createdAt" ).exists() )
         .andExpect( jsonPath( "$.id" ).doesNotExist() )
         .andReturn().getResponse().getContentAsString();

      String code = body.replaceAll( ".*\"code\":\"([^\"]+)\".*", "$1" );
      assertThat( repository.findByCode( code ) ).isPresent();

      mockMvc.perform( get( "/" + code ) )
         .andExpect( status().isFound() )
         .andExpect( header().string( "Location", URL ) );
   }

   @Test
   void testShorten_givenInvalidUrl_thenReturnBadRequest() throws Exception {
      mockMvc.perform( post( "/api/links" )
            .contentType( MediaType.APPLICATION_JSON )
            .content( "{\"url\":\"ftp://example.com\"}" ) )
         .andExpect( status().isBadRequest() )
         .andExpect( jsonPath( "$.detail" ).exists() );
   }

   @Test
   void testRedirect_givenUnknownCode_thenReturnNotFound() throws Exception {
      mockMvc.perform( get( "/doesNotExist" ) )
         .andExpect( status().isNotFound() );
   }
}
