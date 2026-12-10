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
 * One of the Workspace&apos;s Frequency caps (ADR 0137): at most `maxMessages` marketing messages to oneDestination on the Channel per rolling `periodMinutes`. A cap with a country is for the numbers ofthat country and outranks the Channel&apos;s own; one with no maximum removes the cap there. EveryBroadcast and Automation message counts; Transactional messages and Test sends do not.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class FrequencyCap implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link FrequencyCap} and sets the default values.
     */
    public FrequencyCap() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link FrequencyCap}
     */
    @jakarta.annotation.Nonnull
    public static FrequencyCap createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new FrequencyCap();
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
     * Gets the channel property value. The Channel it counts on
     * @return a {@link FrequencyCapChannel}
     */
    @jakarta.annotation.Nullable
    public FrequencyCapChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the country property value. The country of the numbers it is for, on a phone Channel only; null for every Destination onthe Channel
     * @return a {@link CountryCode}
     */
    @jakarta.annotation.Nullable
    public CountryCode getCountry() {
        return this.backingStore.get("country");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(FrequencyCapChannel::forValue)); });
        deserializerMap.put("country", (n) -> { this.setCountry(n.getObjectValue(CountryCode::createFromDiscriminatorValue)); });
        deserializerMap.put("maxMessages", (n) -> { this.setMaxMessages(n.getObjectValue(FrequencyCapMaxMessages::createFromDiscriminatorValue)); });
        deserializerMap.put("periodMinutes", (n) -> { this.setPeriodMinutes(n.getObjectValue(FrequencyCapPeriodMinutes::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the maxMessages property value. The most marketing messages one Destination receives in the period; null removes the cap
     * @return a {@link FrequencyCapMaxMessages}
     */
    @jakarta.annotation.Nullable
    public FrequencyCapMaxMessages getMaxMessages() {
        return this.backingStore.get("maxMessages");
    }
    /**
     * Gets the periodMinutes property value. The rolling period in minutes; null exactly when the maximum is
     * @return a {@link FrequencyCapPeriodMinutes}
     */
    @jakarta.annotation.Nullable
    public FrequencyCapPeriodMinutes getPeriodMinutes() {
        return this.backingStore.get("periodMinutes");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("country", this.getCountry());
        writer.writeObjectValue("maxMessages", this.getMaxMessages());
        writer.writeObjectValue("periodMinutes", this.getPeriodMinutes());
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
     * Sets the channel property value. The Channel it counts on
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final FrequencyCapChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the country property value. The country of the numbers it is for, on a phone Channel only; null for every Destination onthe Channel
     * @param value Value to set for the country property.
     */
    public void setCountry(@jakarta.annotation.Nullable final CountryCode value) {
        this.backingStore.set("country", value);
    }
    /**
     * Sets the maxMessages property value. The most marketing messages one Destination receives in the period; null removes the cap
     * @param value Value to set for the maxMessages property.
     */
    public void setMaxMessages(@jakarta.annotation.Nullable final FrequencyCapMaxMessages value) {
        this.backingStore.set("maxMessages", value);
    }
    /**
     * Sets the periodMinutes property value. The rolling period in minutes; null exactly when the maximum is
     * @param value Value to set for the periodMinutes property.
     */
    public void setPeriodMinutes(@jakarta.annotation.Nullable final FrequencyCapPeriodMinutes value) {
        this.backingStore.set("periodMinutes", value);
    }
}
