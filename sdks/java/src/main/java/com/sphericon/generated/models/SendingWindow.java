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
 * One of the Workspace&apos;s Sending windows (ADR 0134): the hours of each day of the week, in therecipient&apos;s local time, in which a marketing message on the Channel may go out; a day it does notlist stays closed. A window with a country is for the numbers of that country and outranks theChannel&apos;s own. It opens at least once a week.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendingWindow implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SendingWindow} and sets the default values.
     */
    public SendingWindow() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SendingWindow}
     */
    @jakarta.annotation.Nonnull
    public static SendingWindow createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SendingWindow();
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
     * Gets the channel property value. The Channel it holds
     * @return a {@link SendingWindowChannel}
     */
    @jakarta.annotation.Nullable
    public SendingWindowChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the country property value. The country of the numbers it is for; null for every number on the Channel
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(SendingWindowChannel::forValue)); });
        deserializerMap.put("country", (n) -> { this.setCountry(n.getObjectValue(CountryCode::createFromDiscriminatorValue)); });
        deserializerMap.put("hours", (n) -> { this.setHours(n.getCollectionOfObjectValues(SendingWindowHours::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the hours property value. The hours it is open, at most one entry per day
     * @return a {@link java.util.List<SendingWindowHours>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SendingWindowHours> getHours() {
        return this.backingStore.get("hours");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("country", this.getCountry());
        writer.writeCollectionOfObjectValues("hours", this.getHours());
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
     * Sets the channel property value. The Channel it holds
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final SendingWindowChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the country property value. The country of the numbers it is for; null for every number on the Channel
     * @param value Value to set for the country property.
     */
    public void setCountry(@jakarta.annotation.Nullable final CountryCode value) {
        this.backingStore.set("country", value);
    }
    /**
     * Sets the hours property value. The hours it is open, at most one entry per day
     * @param value Value to set for the hours property.
     */
    public void setHours(@jakarta.annotation.Nullable final java.util.List<SendingWindowHours> value) {
        this.backingStore.set("hours", value);
    }
}
