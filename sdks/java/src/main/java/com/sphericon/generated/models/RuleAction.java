package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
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
 * Composed type wrapper for classes {@link ApplyTagAction}, {@link EnrollAction}, {@link HttpAction}, {@link NotifyAction}, {@link RecordOptOutAction}, {@link RemoveTagAction}, {@link SetFieldAction}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RuleAction implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RuleAction} and sets the default values.
     */
    public RuleAction() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RuleAction}
     */
    @jakarta.annotation.Nonnull
    public static RuleAction createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final RuleAction result = new RuleAction();
        final ParseNode mappingValueNode = parseNode.getChildNode("type");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("apply_tag".equalsIgnoreCase(mappingValue)) {
                result.setApplyTagAction(new ApplyTagAction());
            } else if ("enroll".equalsIgnoreCase(mappingValue)) {
                result.setEnrollAction(new EnrollAction());
            } else if ("http".equalsIgnoreCase(mappingValue)) {
                result.setHttpAction(new HttpAction());
            } else if ("notify".equalsIgnoreCase(mappingValue)) {
                result.setNotifyAction(new NotifyAction());
            } else if ("record_opt_out".equalsIgnoreCase(mappingValue)) {
                result.setRecordOptOutAction(new RecordOptOutAction());
            } else if ("remove_tag".equalsIgnoreCase(mappingValue)) {
                result.setRemoveTagAction(new RemoveTagAction());
            } else if ("set_field".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldAction(new SetFieldAction());
            }
        }
        return result;
    }
    /**
     * Gets the ApplyTagAction property value. Composed type representation for type {@link ApplyTagAction}
     * @return a {@link ApplyTagAction}
     */
    @jakarta.annotation.Nullable
    public ApplyTagAction getApplyTagAction() {
        return this.backingStore.get("applyTagAction");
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
     * Gets the EnrollAction property value. Composed type representation for type {@link EnrollAction}
     * @return a {@link EnrollAction}
     */
    @jakarta.annotation.Nullable
    public EnrollAction getEnrollAction() {
        return this.backingStore.get("enrollAction");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getApplyTagAction() != null) {
            return this.getApplyTagAction().getFieldDeserializers();
        } else if (this.getEnrollAction() != null) {
            return this.getEnrollAction().getFieldDeserializers();
        } else if (this.getHttpAction() != null) {
            return this.getHttpAction().getFieldDeserializers();
        } else if (this.getNotifyAction() != null) {
            return this.getNotifyAction().getFieldDeserializers();
        } else if (this.getRecordOptOutAction() != null) {
            return this.getRecordOptOutAction().getFieldDeserializers();
        } else if (this.getRemoveTagAction() != null) {
            return this.getRemoveTagAction().getFieldDeserializers();
        } else if (this.getSetFieldAction() != null) {
            return this.getSetFieldAction().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the HttpAction property value. Composed type representation for type {@link HttpAction}
     * @return a {@link HttpAction}
     */
    @jakarta.annotation.Nullable
    public HttpAction getHttpAction() {
        return this.backingStore.get("httpAction");
    }
    /**
     * Gets the NotifyAction property value. Composed type representation for type {@link NotifyAction}
     * @return a {@link NotifyAction}
     */
    @jakarta.annotation.Nullable
    public NotifyAction getNotifyAction() {
        return this.backingStore.get("notifyAction");
    }
    /**
     * Gets the RecordOptOutAction property value. Composed type representation for type {@link RecordOptOutAction}
     * @return a {@link RecordOptOutAction}
     */
    @jakarta.annotation.Nullable
    public RecordOptOutAction getRecordOptOutAction() {
        return this.backingStore.get("recordOptOutAction");
    }
    /**
     * Gets the RemoveTagAction property value. Composed type representation for type {@link RemoveTagAction}
     * @return a {@link RemoveTagAction}
     */
    @jakarta.annotation.Nullable
    public RemoveTagAction getRemoveTagAction() {
        return this.backingStore.get("removeTagAction");
    }
    /**
     * Gets the SetFieldAction property value. Composed type representation for type {@link SetFieldAction}
     * @return a {@link SetFieldAction}
     */
    @jakarta.annotation.Nullable
    public SetFieldAction getSetFieldAction() {
        return this.backingStore.get("setFieldAction");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getApplyTagAction() != null) {
            writer.writeObjectValue(null, this.getApplyTagAction());
        } else if (this.getEnrollAction() != null) {
            writer.writeObjectValue(null, this.getEnrollAction());
        } else if (this.getHttpAction() != null) {
            writer.writeObjectValue(null, this.getHttpAction());
        } else if (this.getNotifyAction() != null) {
            writer.writeObjectValue(null, this.getNotifyAction());
        } else if (this.getRecordOptOutAction() != null) {
            writer.writeObjectValue(null, this.getRecordOptOutAction());
        } else if (this.getRemoveTagAction() != null) {
            writer.writeObjectValue(null, this.getRemoveTagAction());
        } else if (this.getSetFieldAction() != null) {
            writer.writeObjectValue(null, this.getSetFieldAction());
        }
    }
    /**
     * Sets the ApplyTagAction property value. Composed type representation for type {@link ApplyTagAction}
     * @param value Value to set for the ApplyTagAction property.
     */
    public void setApplyTagAction(@jakarta.annotation.Nullable final ApplyTagAction value) {
        this.backingStore.set("applyTagAction", value);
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
     * Sets the EnrollAction property value. Composed type representation for type {@link EnrollAction}
     * @param value Value to set for the EnrollAction property.
     */
    public void setEnrollAction(@jakarta.annotation.Nullable final EnrollAction value) {
        this.backingStore.set("enrollAction", value);
    }
    /**
     * Sets the HttpAction property value. Composed type representation for type {@link HttpAction}
     * @param value Value to set for the HttpAction property.
     */
    public void setHttpAction(@jakarta.annotation.Nullable final HttpAction value) {
        this.backingStore.set("httpAction", value);
    }
    /**
     * Sets the NotifyAction property value. Composed type representation for type {@link NotifyAction}
     * @param value Value to set for the NotifyAction property.
     */
    public void setNotifyAction(@jakarta.annotation.Nullable final NotifyAction value) {
        this.backingStore.set("notifyAction", value);
    }
    /**
     * Sets the RecordOptOutAction property value. Composed type representation for type {@link RecordOptOutAction}
     * @param value Value to set for the RecordOptOutAction property.
     */
    public void setRecordOptOutAction(@jakarta.annotation.Nullable final RecordOptOutAction value) {
        this.backingStore.set("recordOptOutAction", value);
    }
    /**
     * Sets the RemoveTagAction property value. Composed type representation for type {@link RemoveTagAction}
     * @param value Value to set for the RemoveTagAction property.
     */
    public void setRemoveTagAction(@jakarta.annotation.Nullable final RemoveTagAction value) {
        this.backingStore.set("removeTagAction", value);
    }
    /**
     * Sets the SetFieldAction property value. Composed type representation for type {@link SetFieldAction}
     * @param value Value to set for the SetFieldAction property.
     */
    public void setSetFieldAction(@jakarta.annotation.Nullable final SetFieldAction value) {
        this.backingStore.set("setFieldAction", value);
    }
}
