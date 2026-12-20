package dev.ian.urls.shortener.metrics;

import dev.ian.urls.shortener.domain.InvalidUrlReason;
import io.micrometer.core.instrument.Counter;
import io.micrometer.core.instrument.MeterRegistry;
import org.springframework.context.event.EventListener;
import org.springframework.stereotype.Component;

import java.util.EnumMap;
import java.util.Map;

@Component
public class RejectedLinkMetrics {

   private static final String REJECTED_LINKS_METER_NAME = "shortener.links.rejected";

   private final Map< InvalidUrlReason, Counter > counters = new EnumMap<>( InvalidUrlReason.class );

   public RejectedLinkMetrics( MeterRegistry registry ) {
      for ( var reason : InvalidUrlReason.values() ) {
         counters.put( reason, registerCounter( registry, reason ) );
      }
   }

   @EventListener
   void onUrlRejected( Events.UrlRejected urlRejected ) {
      counters.get( urlRejected.reason() ).increment();
   }

   private static Counter registerCounter( MeterRegistry registry, InvalidUrlReason reason ) {
      return Counter.builder( REJECTED_LINKS_METER_NAME )
         .tags( "reason", reason.getTagValue() )
         .description( "short link requests rejected, by reason" )
         .register( registry );
   }

}
