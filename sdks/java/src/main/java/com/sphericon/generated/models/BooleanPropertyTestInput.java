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
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BooleanPropertyTestInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BooleanPropertyTestInput} and sets the default values.
     */
    public BooleanPropertyTestInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BooleanPropertyTestInput}
     */
    @jakarta.annotation.Nonnull
    public static BooleanPropertyTestInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BooleanPropertyTestInput();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(BooleanPropertyTestInputKind::forValue)); });
        deserializerMap.put("operator", (n) -> { this.setOperator(n.getEnumValue(BooleanPropertyOperator::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link BooleanPropertyTestInputKind}
     */
    @jakarta.annotation.Nullable
    public BooleanPropertyTestInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the operator property value. Compare a boolean Event property with true or false.
     * @return a {@link BooleanPropertyOperator}
     */
    @jakarta.annotation.Nullable
    public BooleanPropertyOperator getOperator() {
        return this.backingStore.get("operator");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("kind", this.getKind());
        writer.writeEnumValue("operator", this.getOperator());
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
    public void setKind(@jakarta.annotation.Nullable final BooleanPropertyTestInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the operator property value. Compare a boolean Event property with true or false.
     * @param value Value to set for the operator property.
     */
    public void setOperator(@jakarta.annotation.Nullable final BooleanPropertyOperator value) {
        this.backingStore.set("operator", value);
    }
}
