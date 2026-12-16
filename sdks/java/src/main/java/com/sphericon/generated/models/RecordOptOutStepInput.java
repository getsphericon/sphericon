package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
import java.util.UUID;
/**
 * A Step that records an opt-out, as a request writes it. It is checked when saved as the API&apos;s create of an Unsubscribe is: `sms` and `telegram` take `everything` only, `email` takes `everything`, `broadcasts` or an Automation of the Workspace, archived or not.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RecordOptOutStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RecordOptOutStepInput} and sets the default values.
     */
    public RecordOptOutStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RecordOptOutStepInput}
     */
    @jakarta.annotation.Nonnull
    public static RecordOptOutStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RecordOptOutStepInput();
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
     * Gets the channel property value. The Channel whose Destination opts out
     * @return a {@link ChannelStateChannel}
     */
    @jakarta.annotation.Nullable
    public ChannelStateChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ChannelStateChannel::forValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(SendingSourceInput::createFromDiscriminatorValue)); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(RecordOptOutStepInputType::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Step&apos;s id; omitted, the Step is given one
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the sendingSource property value. What the Contact leaves
     * @return a {@link SendingSourceInput}
     */
    @jakarta.annotation.Nullable
    public SendingSourceInput getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link RecordOptOutStepInputType}
     */
    @jakarta.annotation.Nullable
    public RecordOptOutStepInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeUUIDValue("id", this.getId());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
        writer.writeEnumValue("type", this.getType());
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
     * Sets the channel property value. The Channel whose Destination opts out
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ChannelStateChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the id property value. The Step&apos;s id; omitted, the Step is given one
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the sendingSource property value. What the Contact leaves
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final SendingSourceInput value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final RecordOptOutStepInputType value) {
        this.backingStore.set("type", value);
    }
}
