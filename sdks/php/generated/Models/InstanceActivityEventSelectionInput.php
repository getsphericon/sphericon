<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A trusted activity Event written by the Instance.
*/
class InstanceActivityEventSelectionInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new InstanceActivityEventSelectionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return InstanceActivityEventSelectionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): InstanceActivityEventSelectionInput {
        return new InstanceActivityEventSelectionInput();
    }

    /**
     * Gets the action property value. Instance activity actions recorded in the Workspace selected by Staff.Only the Instance can write these actions. They enter the Activity Workspace as ordinaryEvents and pass through its usual Rule, Automation and Webhook checks.
     * @return InstanceActivityAction|null
    */
    public function getAction(): ?InstanceActivityAction {
        $val = $this->getBackingStore()->get('action');
        if (is_null($val) || $val instanceof InstanceActivityAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'action'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'action' => fn(ParseNode $n) => $o->setAction($n->getEnumValue(InstanceActivityAction::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(InstanceActivityEventSelectionInput_kind::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return InstanceActivityEventSelectionInput_kind|null
    */
    public function getKind(): ?InstanceActivityEventSelectionInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof InstanceActivityEventSelectionInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('action', $this->getAction());
        $writer->writeEnumValue('kind', $this->getKind());
    }

    /**
     * Sets the action property value. Instance activity actions recorded in the Workspace selected by Staff.Only the Instance can write these actions. They enter the Activity Workspace as ordinaryEvents and pass through its usual Rule, Automation and Webhook checks.
     * @param InstanceActivityAction|null $value Value to set for the action property.
    */
    public function setAction(?InstanceActivityAction $value): void {
        $this->getBackingStore()->set('action', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the kind property value. The kind property
     * @param InstanceActivityEventSelectionInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?InstanceActivityEventSelectionInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
