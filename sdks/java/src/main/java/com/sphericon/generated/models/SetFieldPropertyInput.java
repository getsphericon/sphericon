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
 * A Set field that copies one property of an Event, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetFieldPropertyInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetFieldPropertyInput} and sets the default values.
     */
    public SetFieldPropertyInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetFieldPropertyInput}
     */
    @jakarta.annotation.Nonnull
    public static SetFieldPropertyInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SetFieldPropertyInput();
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
        deserializerMap.put("key", (n) -> { this.setKey(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SetFieldPropertyInputKind::forValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getObjectValue(RulePropertySourceInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the key property value. The property&apos;s key
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKey() {
        return this.backingStore.get("key");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link SetFieldPropertyInputKind}
     */
    @jakarta.annotation.Nullable
    public SetFieldPropertyInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the subject property value. Whose property it is: a Rule admits only `trigger`, the Event it fired on
     * @return a {@link RulePropertySourceInput}
     */
    @jakarta.annotation.Nullable
    public RulePropertySourceInput getSubject() {
        return this.backingStore.get("subject");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("key", this.getKey());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("subject", this.getSubject());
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
     * Sets the key property value. The property&apos;s key
     * @param value Value to set for the key property.
     */
    public void setKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("key", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SetFieldPropertyInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the subject property value. Whose property it is: a Rule admits only `trigger`, the Event it fired on
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final RulePropertySourceInput value) {
        this.backingStore.set("subject", value);
    }
}
