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
 * A test of a Branch property from `of`, using a literal property key. List tests apply to the triggering or awaited Event.HTTP response properties take text, number, or presence tests.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BranchPropertyLeafInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BranchPropertyLeafInput} and sets the default values.
     */
    public BranchPropertyLeafInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BranchPropertyLeafInput}
     */
    @jakarta.annotation.Nonnull
    public static BranchPropertyLeafInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BranchPropertyLeafInput();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("key", (n) -> { this.setKey(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(BranchPropertyLeafInputKind::forValue)); });
        deserializerMap.put("of", (n) -> { this.setOf(n.getObjectValue(BranchPropertySourceInput::createFromDiscriminatorValue)); });
        deserializerMap.put("test", (n) -> { this.setTest(n.getObjectValue(EventPropertyTestInput::createFromDiscriminatorValue)); });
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
     * @return a {@link BranchPropertyLeafInputKind}
     */
    @jakarta.annotation.Nullable
    public BranchPropertyLeafInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the of property value. Whose property it is
     * @return a {@link BranchPropertySourceInput}
     */
    @jakarta.annotation.Nullable
    public BranchPropertySourceInput getOf() {
        return this.backingStore.get("of");
    }
    /**
     * Gets the test property value. What it asks of the property&apos;s value
     * @return a {@link EventPropertyTestInput}
     */
    @jakarta.annotation.Nullable
    public EventPropertyTestInput getTest() {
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
        writer.writeObjectValue("of", this.getOf());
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
    public void setKind(@jakarta.annotation.Nullable final BranchPropertyLeafInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the of property value. Whose property it is
     * @param value Value to set for the of property.
     */
    public void setOf(@jakarta.annotation.Nullable final BranchPropertySourceInput value) {
        this.backingStore.set("of", value);
    }
    /**
     * Sets the test property value. What it asks of the property&apos;s value
     * @param value Value to set for the test property.
     */
    public void setTest(@jakarta.annotation.Nullable final EventPropertyTestInput value) {
        this.backingStore.set("test", value);
    }
}
