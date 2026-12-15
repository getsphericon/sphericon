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
 * A Set field Step&apos;s copy of one property, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetFieldStepPropertyInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetFieldStepPropertyInput} and sets the default values.
     */
    public SetFieldStepPropertyInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetFieldStepPropertyInput}
     */
    @jakarta.annotation.Nonnull
    public static SetFieldStepPropertyInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SetFieldStepPropertyInput();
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
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SetFieldStepPropertyInputKind::forValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getObjectValue(StepPropertySourceInput::createFromDiscriminatorValue)); });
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
     * @return a {@link SetFieldStepPropertyInputKind}
     */
    @jakarta.annotation.Nullable
    public SetFieldStepPropertyInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the subject property value. Whose property it is: `trigger`, `awaited` with the name of a Wait for event, or `http` with the name of an HTTP step, that can come before the Step (refused on save otherwise)
     * @return a {@link StepPropertySourceInput}
     */
    @jakarta.annotation.Nullable
    public StepPropertySourceInput getSubject() {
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
    public void setKind(@jakarta.annotation.Nullable final SetFieldStepPropertyInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the subject property value. Whose property it is: `trigger`, `awaited` with the name of a Wait for event, or `http` with the name of an HTTP step, that can come before the Step (refused on save otherwise)
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final StepPropertySourceInput value) {
        this.backingStore.set("subject", value);
    }
}
