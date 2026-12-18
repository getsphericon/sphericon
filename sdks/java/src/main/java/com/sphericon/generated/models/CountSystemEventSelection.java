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
 * A System action and the explicit set of Channels to count. An action without a Channel takes an empty set.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CountSystemEventSelection implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CountSystemEventSelection} and sets the default values.
     */
    public CountSystemEventSelection() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CountSystemEventSelection}
     */
    @jakarta.annotation.Nonnull
    public static CountSystemEventSelection createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CountSystemEventSelection();
    }
    /**
     * Gets the action property value. A System action whose occurrences can be counted by a Condition.
     * @return a {@link CountSystemEventAction}
     */
    @jakarta.annotation.Nullable
    public CountSystemEventAction getAction() {
        return this.backingStore.get("action");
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
     * Gets the channels property value. The channels property
     * @return a {@link java.util.List<ChannelStateChannel>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ChannelStateChannel> getChannels() {
        return this.backingStore.get("channels");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("action", (n) -> { this.setAction(n.getEnumValue(CountSystemEventAction::forValue)); });
        deserializerMap.put("channels", (n) -> { this.setChannels(n.getCollectionOfEnumValues(ChannelStateChannel::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(CountSystemEventSelectionKind::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link CountSystemEventSelectionKind}
     */
    @jakarta.annotation.Nullable
    public CountSystemEventSelectionKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("action", this.getAction());
        writer.writeCollectionOfEnumValues("channels", this.getChannels());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. A System action whose occurrences can be counted by a Condition.
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final CountSystemEventAction value) {
        this.backingStore.set("action", value);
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
     * Sets the channels property value. The channels property
     * @param value Value to set for the channels property.
     */
    public void setChannels(@jakarta.annotation.Nullable final java.util.List<ChannelStateChannel> value) {
        this.backingStore.set("channels", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final CountSystemEventSelectionKind value) {
        this.backingStore.set("kind", value);
    }
}
