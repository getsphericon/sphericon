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
 * A test of a Contact&apos;s text attribute
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttributeLeafInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttributeLeafInput} and sets the default values.
     */
    public AttributeLeafInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttributeLeafInput}
     */
    @jakarta.annotation.Nonnull
    public static AttributeLeafInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AttributeLeafInput();
    }
    /**
     * Gets the attribute property value. The attribute tested. A Contact holds a `country` as its ISO 3166-1 alpha-2 code (`DE`), a`locale` as a language tag (`en-US`), a `time_zone` as an IANA name (`Europe/Berlin`) and a `phone`as an E.164 number (`+4930123456`).
     * @return a {@link ContactAttribute}
     */
    @jakarta.annotation.Nullable
    public ContactAttribute getAttribute() {
        return this.backingStore.get("attribute");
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
        deserializerMap.put("attribute", (n) -> { this.setAttribute(n.getEnumValue(ContactAttribute::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AttributeLeafInputKind::forValue)); });
        deserializerMap.put("test", (n) -> { this.setTest(n.getObjectValue(AttributeTestInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link AttributeLeafInputKind}
     */
    @jakarta.annotation.Nullable
    public AttributeLeafInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the test property value. What it asks of the attribute
     * @return a {@link AttributeTestInput}
     */
    @jakarta.annotation.Nullable
    public AttributeTestInput getTest() {
        return this.backingStore.get("test");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("attribute", this.getAttribute());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("test", this.getTest());
    }
    /**
     * Sets the attribute property value. The attribute tested. A Contact holds a `country` as its ISO 3166-1 alpha-2 code (`DE`), a`locale` as a language tag (`en-US`), a `time_zone` as an IANA name (`Europe/Berlin`) and a `phone`as an E.164 number (`+4930123456`).
     * @param value Value to set for the attribute property.
     */
    public void setAttribute(@jakarta.annotation.Nullable final ContactAttribute value) {
        this.backingStore.set("attribute", value);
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
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AttributeLeafInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the test property value. What it asks of the attribute
     * @param value Value to set for the test property.
     */
    public void setTest(@jakarta.annotation.Nullable final AttributeTestInput value) {
        this.backingStore.set("test", value);
    }
}
