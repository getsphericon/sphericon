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
 * A test of a Contact&apos;s text attribute
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttributeLeaf implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttributeLeaf} and sets the default values.
     */
    public AttributeLeaf() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttributeLeaf}
     */
    @jakarta.annotation.Nonnull
    public static AttributeLeaf createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AttributeLeaf();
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
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AttributeLeafKind::forValue)); });
        deserializerMap.put("test", (n) -> { this.setTest(n.getObjectValue(AttributeTest::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link AttributeLeafKind}
     */
    @jakarta.annotation.Nullable
    public AttributeLeafKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the test property value. What it asks of the attribute
     * @return a {@link AttributeTest}
     */
    @jakarta.annotation.Nullable
    public AttributeTest getTest() {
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
    public void setKind(@jakarta.annotation.Nullable final AttributeLeafKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the test property value. What it asks of the attribute
     * @param value Value to set for the test property.
     */
    public void setTest(@jakarta.annotation.Nullable final AttributeTest value) {
        this.backingStore.set("test", value);
    }
}
