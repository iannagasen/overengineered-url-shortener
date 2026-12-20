package dev.ian.urls.shortener.metrics;

import io.micrometer.core.instrument.Counter;
import io.micrometer.core.instrument.MeterRegistry;
import org.springframework.context.event.EventListener;
import org.springframework.stereotype.Component;

@Component
public class LookupMetrics {

   private static final String LOOKUPS_METER_NAME = "shortener.lookups";

   private final Counter foundLookupsCounter;
   private final Counter notFoundLookupsCounter;

   public LookupMetrics( MeterRegistry registry ) {
      this.foundLookupsCounter = Counter.builder( LOOKUPS_METER_NAME )
         .tags( "outcome", "found" )
         .description( "short code lookups, by outcome" )
         .register( registry );

      this.notFoundLookupsCounter = Counter.builder( LOOKUPS_METER_NAME )
         .tags( "outcome", "not_found" )
         .description( "short code lookups, by outcome" )
         .register( registry );
   }

   @EventListener
   void lookupFound( Events.LookupFound e ) {
      foundLookupsCounter.increment();
   }

   @EventListener
   void lookupNotFound( Events.LookupNotFound e ) {
      notFoundLookupsCounter.increment();
   }
}
