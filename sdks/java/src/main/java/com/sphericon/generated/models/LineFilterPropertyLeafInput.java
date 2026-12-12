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
 * A test of one key of the line a line filter is about. It names no subject, and only a `LineKey`is a key of a line.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class LineFilterPropertyLeafInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link LineFilterPropertyLeafInput} and sets the default values.
     */
    public LineFilterPropertyLeafInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link LineFilterPropertyLeafInput}
     */
    @jakarta.annotation.Nonnull
    public static LineFilterPropertyLeafInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new LineFilterPropertyLeafInput();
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
        deserializerMap.put("key", (n) -> { this.setKey(n.getEnumValue(LineKey::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(LineFilterPropertyLeafInputKind::forValue)); });
        deserializerMap.put("test", (n) -> { this.setTest(n.getObjectValue(PropertyTestInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the key property value. The line&apos;s key
     * @return a {@link LineKey}
     */
    @jakarta.annotation.Nullable
    public LineKey getKey() {
        return this.backingStore.get("key");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link LineFilterPropertyLeafInputKind}
     */
    @jakarta.annotation.Nullable
    public LineFilterPropertyLeafInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the test property value. What it asks of the key&apos;s value
     * @return a {@link PropertyTestInput}
     */
    @jakarta.annotation.Nullable
    public PropertyTestInput getTest() {
        return this.backingStore.get("test");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("key", this.getKey());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("test", this.getTest());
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
     * Sets the key property value. The line&apos;s key
     * @param value Value to set for the key property.
     */
    public void setKey(@jakarta.annotation.Nullable final LineKey value) {
        this.backingStore.set("key", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final LineFilterPropertyLeafInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the test property value. What it asks of the key&apos;s value
     * @param value Value to set for the test property.
     */
    public void setTest(@jakarta.annotation.Nullable final PropertyTestInput value) {
        this.backingStore.set("test", value);
    }
}
