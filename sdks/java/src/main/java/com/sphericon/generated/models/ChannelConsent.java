package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A Contact&apos;s consent on one Channel it has, or had, a Destination on
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ChannelConsent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ChannelConsent} and sets the default values.
     */
    public ChannelConsent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ChannelConsent}
     */
    @jakarta.annotation.Nonnull
    public static ChannelConsent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ChannelConsent();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the channel property value. The Channel
     * @return a {@link ChannelStateChannel}
     */
    @jakarta.annotation.Nullable
    public ChannelStateChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the confirmation property value. The Destination&apos;s Confirmation; null when it holds none
     * @return a {@link DestinationConfirmation}
     */
    @jakarta.annotation.Nullable
    public DestinationConfirmation getConfirmation() {
        return this.backingStore.get("confirmation");
    }
    /**
     * Gets the destination property value. The Destination: the lower-cased email address on `email`, the number in E.164 on `sms`, on `telegram` the Telegram user id of the chat that fares best; null when the Contact has none on the Channel now and only its history is read
     * @return a {@link ChannelConsentDestination}
     */
    @jakarta.annotation.Nullable
    public ChannelConsentDestination getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the engagementTracking property value. The Engagement tracking consent of each of the Contact&apos;s Destinations on the Channel: on `telegram` the Telegram user of each of its chats
     * @return a {@link java.util.List<EngagementTrackingConsent>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EngagementTrackingConsent> getEngagementTracking() {
        return this.backingStore.get("engagementTracking");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(9);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ChannelStateChannel::forValue)); });
        deserializerMap.put("confirmation", (n) -> { this.setConfirmation(n.getObjectValue(DestinationConfirmation::createFromDiscriminatorValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getObjectValue(ChannelConsentDestination::createFromDiscriminatorValue)); });
        deserializerMap.put("engagementTracking", (n) -> { this.setEngagementTracking(n.getCollectionOfObjectValues(EngagementTrackingConsent::createFromDiscriminatorValue)); });
        deserializerMap.put("history", (n) -> { this.setHistory(n.getCollectionOfObjectValues(DestinationConsentHistory::createFromDiscriminatorValue)); });
        deserializerMap.put("optedOutBy", (n) -> { this.setOptedOutBy(n.getObjectValue(StandingOptOut::createFromDiscriminatorValue)); });
        deserializerMap.put("optOuts", (n) -> { this.setOptOuts(n.getCollectionOfObjectValues(StandingOptOut::createFromDiscriminatorValue)); });
        deserializerMap.put("state", (n) -> { this.setState(n.getEnumValue(ChannelState::forValue)); });
        deserializerMap.put("suppression", (n) -> { this.setSuppression(n.getObjectValue(DestinationSuppression::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the history property value. The Consent history of each Destination whose consent rows or consent Events name it, the current one first, then past ones by their latest fact
     * @return a {@link java.util.List<DestinationConsentHistory>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<DestinationConsentHistory> getHistory() {
        return this.backingStore.get("history");
    }
    /**
     * Gets the optedOutBy property value. The opt-out that puts the Destination in `opted_out`: of `everything`, else of `broadcasts`; null in every other state
     * @return a {@link StandingOptOut}
     */
    @jakarta.annotation.Nullable
    public StandingOptOut getOptedOutBy() {
        return this.backingStore.get("optedOutBy");
    }
    /**
     * Gets the optOuts property value. Every opt-out that stands on the Destination, one per Sending source, whatever the state: an opt-out of one Automation is listed though the state reads `may_receive`
     * @return a {@link java.util.List<StandingOptOut>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<StandingOptOut> getOptOuts() {
        return this.backingStore.get("optOuts");
    }
    /**
     * Gets the state property value. The Destination&apos;s standing as a Broadcast meets it; `none` on an entry of history only
     * @return a {@link ChannelState}
     */
    @jakarta.annotation.Nullable
    public ChannelState getState() {
        return this.backingStore.get("state");
    }
    /**
     * Gets the suppression property value. The Suppression standing on the Destination; null when none stands
     * @return a {@link DestinationSuppression}
     */
    @jakarta.annotation.Nullable
    public DestinationSuppression getSuppression() {
        return this.backingStore.get("suppression");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("confirmation", this.getConfirmation());
        writer.writeObjectValue("destination", this.getDestination());
        writer.writeCollectionOfObjectValues("engagementTracking", this.getEngagementTracking());
        writer.writeCollectionOfObjectValues("history", this.getHistory());
        writer.writeObjectValue("optedOutBy", this.getOptedOutBy());
        writer.writeCollectionOfObjectValues("optOuts", this.getOptOuts());
        writer.writeEnumValue("state", this.getState());
        writer.writeObjectValue("suppression", this.getSuppression());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the channel property value. The Channel
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ChannelStateChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the confirmation property value. The Destination&apos;s Confirmation; null when it holds none
     * @param value Value to set for the confirmation property.
     */
    public void setConfirmation(@jakarta.annotation.Nullable final DestinationConfirmation value) {
        this.backingStore.set("confirmation", value);
    }
    /**
     * Sets the destination property value. The Destination: the lower-cased email address on `email`, the number in E.164 on `sms`, on `telegram` the Telegram user id of the chat that fares best; null when the Contact has none on the Channel now and only its history is read
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final ChannelConsentDestination value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the engagementTracking property value. The Engagement tracking consent of each of the Contact&apos;s Destinations on the Channel: on `telegram` the Telegram user of each of its chats
     * @param value Value to set for the engagementTracking property.
     */
    public void setEngagementTracking(@jakarta.annotation.Nullable final java.util.List<EngagementTrackingConsent> value) {
        this.backingStore.set("engagementTracking", value);
    }
    /**
     * Sets the history property value. The Consent history of each Destination whose consent rows or consent Events name it, the current one first, then past ones by their latest fact
     * @param value Value to set for the history property.
     */
    public void setHistory(@jakarta.annotation.Nullable final java.util.List<DestinationConsentHistory> value) {
        this.backingStore.set("history", value);
    }
    /**
     * Sets the optedOutBy property value. The opt-out that puts the Destination in `opted_out`: of `everything`, else of `broadcasts`; null in every other state
     * @param value Value to set for the optedOutBy property.
     */
    public void setOptedOutBy(@jakarta.annotation.Nullable final StandingOptOut value) {
        this.backingStore.set("optedOutBy", value);
    }
    /**
     * Sets the optOuts property value. Every opt-out that stands on the Destination, one per Sending source, whatever the state: an opt-out of one Automation is listed though the state reads `may_receive`
     * @param value Value to set for the optOuts property.
     */
    public void setOptOuts(@jakarta.annotation.Nullable final java.util.List<StandingOptOut> value) {
        this.backingStore.set("optOuts", value);
    }
    /**
     * Sets the state property value. The Destination&apos;s standing as a Broadcast meets it; `none` on an entry of history only
     * @param value Value to set for the state property.
     */
    public void setState(@jakarta.annotation.Nullable final ChannelState value) {
        this.backingStore.set("state", value);
    }
    /**
     * Sets the suppression property value. The Suppression standing on the Destination; null when none stands
     * @param value Value to set for the suppression property.
     */
    public void setSuppression(@jakarta.annotation.Nullable final DestinationSuppression value) {
        this.backingStore.set("suppression", value);
    }
    /**
     * Composed type wrapper for classes {@link ChannelConsentDestinationMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ChannelConsentDestination implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ChannelConsentDestination} and sets the default values.
         */
        public ChannelConsentDestination() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ChannelConsentDestination}
         */
        @jakarta.annotation.Nonnull
        public static ChannelConsentDestination createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ChannelConsentDestination result = new ChannelConsentDestination();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setChannelConsentDestinationMember1(new ChannelConsentDestinationMember1());
            }
            return result;
        }
        /**
         * Gets the backingStore property value. Stores model information.
         * @return a {@link BackingStore}
         */
        @jakarta.annotation.Nonnull
        public BackingStore getBackingStore() {
            return this.backingStore;
        }
        /**
         * Gets the ChannelConsent_destinationMember1 property value. Composed type representation for type {@link ChannelConsentDestinationMember1}
         * @return a {@link ChannelConsentDestinationMember1}
         */
        @jakarta.annotation.Nullable
        public ChannelConsentDestinationMember1 getChannelConsentDestinationMember1() {
            return this.backingStore.get("channelConsentDestinationMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getChannelConsentDestinationMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getChannelConsentDestinationMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getChannelConsentDestinationMember1());
            }
        }
        /**
         * Sets the backingStore property value. Stores model information.
         * @param value Value to set for the backingStore property.
         */
        public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
            Objects.requireNonNull(value);
            this.backingStore = value;
        }
        /**
         * Sets the ChannelConsent_destinationMember1 property value. Composed type representation for type {@link ChannelConsentDestinationMember1}
         * @param value Value to set for the ChannelConsent_destinationMember1 property.
         */
        public void setChannelConsentDestinationMember1(@jakarta.annotation.Nullable final ChannelConsentDestinationMember1 value) {
            this.backingStore.set("channelConsentDestinationMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
}
