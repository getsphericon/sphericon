package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Everything the app holds about one Destination, whether or not a Contact holds it: the state the send path acts on
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class DestinationState implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link DestinationState} and sets the default values.
     */
    public DestinationState() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link DestinationState}
     */
    @jakarta.annotation.Nonnull
    public static DestinationState createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new DestinationState();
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
     * Gets the channel property value. The Channel of the Destination
     * @return a {@link ConsentChannel}
     */
    @jakarta.annotation.Nullable
    public ConsentChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the confirmation property value. The Confirmation the Destination holds; null when it has none
     * @return a {@link ConfirmationResource}
     */
    @jakarta.annotation.Nullable
    public ConfirmationResource getConfirmation() {
        return this.backingStore.get("confirmation");
    }
    /**
     * Gets the destination property value. The Destination as it is stored: the lower-cased email address, the Telegram user id, or the phone number in E.164
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the engagementTracking property value. The Engagement tracking consent, `default` where none is recorded
     * @return a {@link EngagementTrackingConsent}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingConsent getEngagementTracking() {
        return this.backingStore.get("engagementTracking");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ConsentChannel::forValue)); });
        deserializerMap.put("confirmation", (n) -> { this.setConfirmation(n.getObjectValue(ConfirmationResource::createFromDiscriminatorValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("engagementTracking", (n) -> { this.setEngagementTracking(n.getObjectValue(EngagementTrackingConsent::createFromDiscriminatorValue)); });
        deserializerMap.put("suppression", (n) -> { this.setSuppression(n.getObjectValue(SuppressionResource::createFromDiscriminatorValue)); });
        deserializerMap.put("unsubscribes", (n) -> { this.setUnsubscribes(n.getCollectionOfObjectValues(UnsubscribeResource::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the suppression property value. The Suppression that stands; null when none does. A suppressed Destination receives nothing from any surface
     * @return a {@link SuppressionResource}
     */
    @jakarta.annotation.Nullable
    public SuppressionResource getSuppression() {
        return this.backingStore.get("suppression");
    }
    /**
     * Gets the unsubscribes property value. Every opt-out that stands, by Sending source; empty when there is none
     * @return a {@link java.util.List<UnsubscribeResource>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<UnsubscribeResource> getUnsubscribes() {
        return this.backingStore.get("unsubscribes");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("confirmation", this.getConfirmation());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeObjectValue("engagementTracking", this.getEngagementTracking());
        writer.writeObjectValue("suppression", this.getSuppression());
        writer.writeCollectionOfObjectValues("unsubscribes", this.getUnsubscribes());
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
     * Sets the channel property value. The Channel of the Destination
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ConsentChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the confirmation property value. The Confirmation the Destination holds; null when it has none
     * @param value Value to set for the confirmation property.
     */
    public void setConfirmation(@jakarta.annotation.Nullable final ConfirmationResource value) {
        this.backingStore.set("confirmation", value);
    }
    /**
     * Sets the destination property value. The Destination as it is stored: the lower-cased email address, the Telegram user id, or the phone number in E.164
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the engagementTracking property value. The Engagement tracking consent, `default` where none is recorded
     * @param value Value to set for the engagementTracking property.
     */
    public void setEngagementTracking(@jakarta.annotation.Nullable final EngagementTrackingConsent value) {
        this.backingStore.set("engagementTracking", value);
    }
    /**
     * Sets the suppression property value. The Suppression that stands; null when none does. A suppressed Destination receives nothing from any surface
     * @param value Value to set for the suppression property.
     */
    public void setSuppression(@jakarta.annotation.Nullable final SuppressionResource value) {
        this.backingStore.set("suppression", value);
    }
    /**
     * Sets the unsubscribes property value. Every opt-out that stands, by Sending source; empty when there is none
     * @param value Value to set for the unsubscribes property.
     */
    public void setUnsubscribes(@jakarta.annotation.Nullable final java.util.List<UnsubscribeResource> value) {
        this.backingStore.set("unsubscribes", value);
    }
}
