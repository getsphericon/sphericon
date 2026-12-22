<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A safe reason of a failed read: it carries no text of the Provider.
*/
class SyncRunError implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SyncRunError and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SyncRunError
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SyncRunError {
        return new SyncRunError();
    }

    /**
     * Gets the action property value. What to do about a failure: try again, authorize the Connection again, or wait.
     * @return SyncRunAction|null
    */
    public function getAction(): ?SyncRunAction {
        $val = $this->getBackingStore()->get('action');
        if (is_null($val) || $val instanceof SyncRunAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'action'");
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the code property value. Why a read of a Sync run failed, from the app's own closed set.
     * @return SyncRunErrorCode|null
    */
    public function getCode(): ?SyncRunErrorCode {
        $val = $this->getBackingStore()->get('code');
        if (is_null($val) || $val instanceof SyncRunErrorCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'code'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'action' => fn(ParseNode $n) => $o->setAction($n->getEnumValue(SyncRunAction::class)),
            'code' => fn(ParseNode $n) => $o->setCode($n->getEnumValue(SyncRunErrorCode::class)),
        ];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('action', $this->getAction());
        $writer->writeEnumValue('code', $this->getCode());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the action property value. What to do about a failure: try again, authorize the Connection again, or wait.
     * @param SyncRunAction|null $value Value to set for the action property.
    */
    public function setAction(?SyncRunAction $value): void {
        $this->getBackingStore()->set('action', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the code property value. Why a read of a Sync run failed, from the app's own closed set.
     * @param SyncRunErrorCode|null $value Value to set for the code property.
    */
    public function setCode(?SyncRunErrorCode $value): void {
        $this->getBackingStore()->set('code', $value);
    }

}
