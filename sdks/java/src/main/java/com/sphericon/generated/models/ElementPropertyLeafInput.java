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
 * A scalar test of the current list element. Omitting the key tests the element itself.Providing a key tests that literal key on an object element.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ElementPropertyLeafInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ElementPropertyLeafInput} and sets the default values.
     */
    public ElementPropertyLeafInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ElementPropertyLeafInput}
     */
    @jakarta.annotation.Nonnull
    public static ElementPropertyLeafInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ElementPropertyLeafInput();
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
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(ElementPropertyLeafInputKind::forValue)); });
        deserializerMap.put("test", (n) -> { this.setTest(n.getObjectValue(PropertyTestInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the key property value. The key property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKey() {
        return this.backingStore.get("key");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link ElementPropertyLeafInputKind}
     */
    @jakarta.annotation.Nullable
    public ElementPropertyLeafInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the test property value. What a property test asks of the property&apos;s value, by `kind`. A key the Event lacks failsevery test; a text test fails on a value that is not text; set holds for a text value and notSetfor an explicit null.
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
        writer.writeStringValue("key", this.getKey());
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
     * Sets the key property value. The key property
     * @param value Value to set for the key property.
     */
    public void setKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("key", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final ElementPropertyLeafInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the test property value. What a property test asks of the property&apos;s value, by `kind`. A key the Event lacks failsevery test; a text test fails on a value that is not text; set holds for a text value and notSetfor an explicit null.
     * @param value Value to set for the test property.
     */
    public void setTest(@jakarta.annotation.Nullable final PropertyTestInput value) {
        this.backingStore.set("test", value);
    }
}
