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
/**
 * A test of what sent the message a message&apos;s sent, delivery or engagement System event is about(ADR 0153, ADR 0180): the Broadcast or the Automation named by its id, archived or not, which theEvent carries as its `broadcastId` or `automationId`. A filter of any other action refuses it, andso does one that names a Broadcast or Automation the Workspace does not have.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SentByLeafInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SentByLeafInput} and sets the default values.
     */
    public SentByLeafInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SentByLeafInput}
     */
    @jakarta.annotation.Nonnull
    public static SentByLeafInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SentByLeafInput();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SentByLeafInputKind::forValue)); });
        deserializerMap.put("sender", (n) -> { this.setSender(n.getEnumValue(MessageSender::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Broadcast&apos;s or the Automation&apos;s id
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link SentByLeafInputKind}
     */
    @jakarta.annotation.Nullable
    public SentByLeafInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the sender property value. Whether a Broadcast or an Automation sent it
     * @return a {@link MessageSender}
     */
    @jakarta.annotation.Nullable
    public MessageSender getSender() {
        return this.backingStore.get("sender");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeEnumValue("sender", this.getSender());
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
     * Sets the id property value. The Broadcast&apos;s or the Automation&apos;s id
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SentByLeafInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the sender property value. Whether a Broadcast or an Automation sent it
     * @param value Value to set for the sender property.
     */
    public void setSender(@jakarta.annotation.Nullable final MessageSender value) {
        this.backingStore.set("sender", value);
    }
}
