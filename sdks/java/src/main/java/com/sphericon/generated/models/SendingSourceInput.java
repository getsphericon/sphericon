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
 * A Sending source a request names (ADR 0148)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendingSourceInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SendingSourceInput} and sets the default values.
     */
    public SendingSourceInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SendingSourceInput}
     */
    @jakarta.annotation.Nonnull
    public static SendingSourceInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SendingSourceInput();
    }
    /**
     * Gets the automationId property value. The Automation of an `automation` source; absent on every other kind
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAutomationId() {
        return this.backingStore.get("automationId");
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
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SendingSourceKind::forValue)); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
     * @return a {@link SendingSourceKind}
     */
    @jakarta.annotation.Nullable
    public SendingSourceKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the topicId property value. The Topic of a `topic` source; absent on every other kind
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTopicId() {
        return this.backingStore.get("topicId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("automationId", this.getAutomationId());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("topicId", this.getTopicId());
    }
    /**
     * Sets the automationId property value. The Automation of an `automation` source; absent on every other kind
     * @param value Value to set for the automationId property.
     */
    public void setAutomationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("automationId", value);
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
     * Sets the kind property value. What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SendingSourceKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the topicId property value. The Topic of a `topic` source; absent on every other kind
     * @param value Value to set for the topicId property.
     */
    public void setTopicId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("topicId", value);
    }
}
